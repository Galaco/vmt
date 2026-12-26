package vmt

import (
	"fmt"
	"io"
	"strings"

	keyvalues "github.com/galaco/KeyValues/v2"
)

const (
	materialRootDir = "materials/"
	vmtExtension    = ".vmt"
)

type virtualFilesystem interface {
	GetFile(string) (io.Reader, error)
}

// FromFilesystem loads a material from filesystem
// Its important to note this is the ONLY way to automatically
// resolve patch materials, which are based on the material named by their `include` key
func FromFilesystem(filePath string, fs virtualFilesystem, definition Material) (Material, error) {
	// ensure proper file path
	validatedPath := sanitizeFilePath(filePath)

	kvs, err := readVmtFromFilesystem(validatedPath, fs)
	if err != nil {
		return nil, err
	}

	return FromKeyValues(kvs, definition)
}

func sanitizeFilePath(filePath string) string {
	if !strings.HasPrefix(filePath, materialRootDir) {
		filePath = materialRootDir + filePath
	}

	if !strings.HasSuffix(filePath, vmtExtension) {
		filePath += vmtExtension
	}

	return filePath
}

// maxPatchDepth is how many patch materials may be chained by their includes, as in the engine.
const maxPatchDepth = 10

// readVmtFromFilesystem reads a material, resolving it if it is a patch material.
//
// A patch material, whose root key is "patch", names the material it is based on with its "include" key, which
// may itself be a patch. Its "insert" block sets keys in the included material, adding any that are missing, and its
// "replace" block sets only keys the included material already has. Other keys in a patch are ignored. This is what
// the engine does (materialsystem's ExpandPatchFile): maps use patch materials for their cubemaps, for example.
func readVmtFromFilesystem(path string, fs virtualFilesystem) (*keyvalues.KeyValue, error) {
	root, err := readKeyValuesFromFilesystem(path, fs)
	if err != nil {
		return nil, err
	}
	if !isPatch(root) {
		return root, nil
	}

	insert, replace := keyvalues.NewBlock("insert"), keyvalues.NewBlock("replace")
	for depth := 0; isPatch(root); depth++ {
		if depth == maxPatchDepth {
			return nil, fmt.Errorf("%w: %s", ErrorPatchTooDeep, path)
		}
		// The engine accumulates every patch in the chain before applying them; a patch's values overwrite those
		// of the patches including it.
		if section, err := root.Find("insert"); err == nil && section.IsBlock() {
			insertKeyValues(insert, section, false)
		}
		if section, err := root.Find("replace"); err == nil && section.IsBlock() {
			insertKeyValues(replace, section, false)
		}
		include, err := root.Find("include")
		if err != nil {
			return nil, fmt.Errorf("%w: %s", ErrorPatchMissingInclude, path)
		}
		includePath, err := include.AsString()
		if err != nil || includePath == "" {
			return nil, fmt.Errorf("%w: %s", ErrorPatchMissingInclude, path)
		}
		path = includePath
		if root, err = readKeyValuesFromFilesystem(path, fs); err != nil {
			return nil, err
		}
	}

	insertKeyValues(root, insert, false)
	insertKeyValues(root, replace, true)
	return root, nil
}

func isPatch(kv *keyvalues.KeyValue) bool {
	return strings.EqualFold(kv.Key(), "patch")
}

// insertKeyValues sets each key of src in dst, recursing into blocks. If onlyExisting is set, keys dst lacks are
// skipped rather than added.
func insertKeyValues(dst, src *keyvalues.KeyValue, onlyExisting bool) {
	for _, child := range src.Children() {
		existing, err := dst.Find(child.Key())
		if err != nil {
			existing = nil
		}
		if existing == nil && onlyExisting {
			continue
		}
		if !child.IsBlock() {
			value, _ := child.AsString()
			if existing != nil && !existing.IsBlock() {
				_ = existing.SetValue(value)
				continue
			}
			setChild(dst, existing, keyvalues.NewKeyValue(child.Key(), value))
			continue
		}
		if existing == nil || !existing.IsBlock() {
			block := keyvalues.NewBlock(child.Key())
			setChild(dst, existing, block)
			existing = block
		}
		insertKeyValues(existing, child, onlyExisting)
	}
}

// setChild adds child to dst, in place of old if old is not nil. old is the first child of dst with child's key.
func setChild(dst, old, child *keyvalues.KeyValue) {
	if old != nil {
		_ = dst.RemoveChild(old.Key())
	}
	_ = dst.AddChild(child)
}

// ReadKeyValues loads a keyvalues file.
// Its just a simple wrapper that combines the KeyValues library and
// the filesystem module.
func readKeyValuesFromFilesystem(filePath string, fs virtualFilesystem) (*keyvalues.KeyValue, error) {
	stream, err := fs.GetFile(filePath)
	if err != nil {
		return nil, err
	}

	return keyValuesFromStream(stream)
}
