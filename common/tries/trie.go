package tries

// TrieNode represents a node in a prefix tree.
type TrieNode struct {
	Children map[rune]*TrieNode
	IsEnd    bool
}

// NewTrieNode initializes a TrieNode with an empty children map.
func NewTrieNode() *TrieNode {
	return &TrieNode{
		Children: make(map[rune]*TrieNode),
	}
}

// PrefixTree represents a trie data structure.
type PrefixTree struct {
	root *TrieNode
}

// NewPrefixTree creates an empty PrefixTree.
func NewPrefixTree() *PrefixTree {
	return &PrefixTree{
		root: NewTrieNode(),
	}
}

// Insert adds a word into the prefix tree.
func (t *PrefixTree) Insert(word string) {
	curr := t.root
	for _, ch := range word {
		if _, ok := curr.Children[ch]; !ok {
			curr.Children[ch] = NewTrieNode()
		}
		curr = curr.Children[ch]
	}
	curr.IsEnd = true
}

// Root returns the root node of the prefix tree.
func (t *PrefixTree) Root() *TrieNode {
	return t.root
}
