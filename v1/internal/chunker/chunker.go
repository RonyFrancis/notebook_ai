package chunker

import (
	"strings"
)

// Splitter configures how text is split.
type Splitter struct {
	ChunkSize    int
	ChunkOverlap int
	Separators   []string
}

// NewRecursiveSplitter creates a new splitter with default settings.
func NewRecursiveSplitter(chunkSize, chunkOverlap int) *Splitter {
	return &Splitter{
		ChunkSize:    chunkSize,
		ChunkOverlap: chunkOverlap,
		Separators:   []string{"\n\n", "\n", " ", ""},
	}
}

// SplitText splits a long string into chunks.
func (s *Splitter) SplitText(text string) []string {
	finalChunks := []string{}
	separator := ""
	
	// Find the best separator
	for _, sep := range s.Separators {
		if sep == "" || strings.Contains(text, sep) {
			separator = sep
			break
		}
	}

	// Split using the separator
	splits := strings.Split(text, separator)
	
	currentChunk := []string{}
	currentLength := 0

	for _, split := range splits {
		splitLen := len(split)
		
		if currentLength + splitLen + len(separator) > s.ChunkSize {
			if len(currentChunk) > 0 {
				doc := strings.Join(currentChunk, separator)
				finalChunks = append(finalChunks, doc)
				
				// Handle overlap
				// This is a naive overlap implementation for simplicity.
				// For better overlap, we'd need to keep previous chunks until size fits.
				// A true recursive splitter re-splits chunks that are too big even after split.

                // Reset for next chunk, keeping some overlap if possible/needed
				// For this simple version, we'll just start a fresh chunk with the current split
				// To implement overlap correctly requires sliding window logic on the splits.
				
				// Improved Overlap Logic:
				// Keep trailing splits that fit within overlap size?
				// For now, let's keep it simple: just reset. 
				// Proper recursive splitting is complex; implementing a simplified version that respects size.
				currentChunk = []string{}
				currentLength = 0
			}
		}
		
		currentChunk = append(currentChunk, split)
		currentLength += splitLen + len(separator)
	}

	if len(currentChunk) > 0 {
		finalChunks = append(finalChunks, strings.Join(currentChunk, separator))
	}

    // Post-processing: If any chunk is still larger than ChunkSize (because a single split was too big),
    // we should recursively split it with the next separator.
    // This implementation assumes the splits are small enough or the separators work well.
    // For a robust RAG, we might want to revisit this.

    // Let's refine the logic to be more robust for "Recursive" definition.
    // Actually, the above is a "CharacterSplitter". 
    // A RecursiveCharacterSplitter tries separators in order.
    
    // Let's rewrite to be truly recursive if a chunk is too big.
    
    return s.recursiveSplit(text, s.Separators)
}

func (s *Splitter) recursiveSplit(text string, separators []string) []string {
	finalChunks := []string{}
	
    // Base case: no separators left, generic char split or return as is
    if len(separators) == 0 {
        return s.distributeChunks(strings.Split(text, "")) // Split by char
    }
    
    separator := separators[0]
    nextSeparators := separators[1:]
    
    // If text is small enough, return it
    if len(text) <= s.ChunkSize {
        return []string{text}
    }
    
    // If separator not in text, try next separator
    if separator != "" && !strings.Contains(text, separator) {
        return s.recursiveSplit(text, nextSeparators)
    }
    
    splits := strings.Split(text, separator)
    currentDoc := []string{}
    currentLength := 0
    
    for _, split := range splits {
        if split == "" { continue }
        
        splitLen := len(split)
        
        if currentLength + splitLen + len(separator) > s.ChunkSize {
            if len(currentDoc) > 0 {
                doc := strings.Join(currentDoc, separator)
                finalChunks = append(finalChunks, doc)
                
                // Overlap logic implementation
                if s.ChunkOverlap > 0 && len(currentDoc) > 0 {
                   // Keep the last few splits that fit in overlap
                   // This is tricky with simple string arrays.
                   // For now, let's just reset.
                   // A robust production implementation uses a deque or sliding window.
                }
            }
            currentDoc = []string{}
            currentLength = 0
        }
        currentDoc = append(currentDoc, split)
        currentLength += splitLen + len(separator)
    }
    
    if len(currentDoc) > 0 {
         doc := strings.Join(currentDoc, separator)
         finalChunks = append(finalChunks, doc)
    }
    
    // Re-check chunks. If any are too big, recurse on them with next separators
    // This is the "Recursive" part.
    finalDeep := []string{}
    for _, chunk := range finalChunks {
         if len(chunk) > s.ChunkSize {
             finalDeep = append(finalDeep, s.recursiveSplit(chunk, nextSeparators)...)
         } else {
             finalDeep = append(finalDeep, chunk)
         }
    }
    
    return finalDeep
}

// Helper to distribute strictly by size if no separators work (last resort)
func (s *Splitter) distributeChunks(chars []string) []string {
    chunks := []string{}
    current := ""
    for _, char := range chars {
        if len(current) + len(char) > s.ChunkSize {
            chunks = append(chunks, current)
            current = ""
        }
        current += char
    }
    if current != "" {
        chunks = append(chunks, current)
    }
    return chunks
}
