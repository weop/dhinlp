# Dhivehi NLP - Go Implementation

A high-performance natural language processing library for the Dhivehi language, built in Go.

## Core Features

### 🔤 Tokenization
- **Sentence Tokenization**: Split text into individual sentences with proper Dhivehi punctuation handling
- **Word Tokenization**: Extract words/tokens with options for punctuation removal and non-Dhivehi character filtering
- **Unicode Support**: Full Thaana script support (Unicode range 0780-07B1)
- **Streaming Processing**: Handle large texts efficiently with memory-conscious processing

### 🌱 Stemming
- **Rule-Based Stemmer**: Remove suffixes using 42+ Dhivehi-specific rules
- **Bulk Operations**: Process multiple words concurrently
- **Custom Rules**: Support for user-defined stemming rules
- **Validation**: Built-in rule testing and validation

### 🛑 Stopword Removal
- **Comprehensive Lists**: Combines POS-based and manually curated stopwords
- **Contextual Removal**: Smart stopword detection based on context
- **Custom Lists**: Support for domain-specific stopword collections
- **Frequency Analysis**: Stopword usage statistics and optimization

### 📊 Language Models
- **N-gram Models**: Generate unigrams, bigrams, trigrams, and higher-order models
- **Probability Calculation**: Statistical language modeling with proper normalization
- **Pre-trained Models**: News corpus-based bigram model for text prediction
- **Custom Training**: Train models on user-provided corpora
- **Model Persistence**: Save/load models in optimized formats

### 📖 Dictionary & Lookup
- **Word Definitions**: Complete radheef.mv dictionary integration
- **Fast Lookup**: Trie-based data structures for O(k) lookup time
- **Fuzzy Matching**: Find words even with spelling variations
- **Word Lists**: Extract words by part-of-speech or other criteria

### 📚 Corpus Management
- **Text Collections**: Pre-loaded corpora (news, stories, tweets, lyrics, textbooks)
- **Custom Corpora**: Import and manage user text collections
- **Metadata Support**: Rich metadata for corpus organization
- **Search & Query**: Full-text search across corpus collections

### 🔍 Text Similarity
- **Trigram Similarity**: Character-level similarity using 3-gram analysis
- **Multiple Algorithms**: Levenshtein distance, Jaccard similarity, semantic similarity
- **Fuzzy Matching**: Find similar words even with character differences
- **Batch Comparison**: Efficient similarity calculation for large datasets

### 🏷️ Text Tagging
- **POS Tagging**: Part-of-speech tagging with database lookup + rule-based fallback
- **Named Entity Recognition**: Identify persons, places, organizations in Dhivehi text
- **Custom Tags**: Support for user-defined tagging rules
- **Confidence Scoring**: Provide confidence levels for tag assignments

## Technical Specifications

### Performance Targets
- **10x faster** tokenization vs Python implementation
- **5x faster** stemming operations
- **50% less memory** usage for large text processing
- **Sub-100ms** API response times
- **1M+ tokens/second** processing capability

### Architecture Features
- **Concurrent Processing**: Leverage Go's goroutines for parallel operations
- **Memory Efficient**: Optimized data structures and memory pooling
- **Database Abstraction**: Support multiple backends (SQLite, PostgreSQL)
- **Plugin System**: Extensible architecture for custom processors
- **Pipeline Architecture**: Chain NLP operations efficiently

### Interfaces
- **Go Package**: Native Go API for integration
- **CLI Tool**: Command-line interface for batch processing
- **REST API**: HTTP API with OpenAPI documentation
- **gRPC Service**: High-performance RPC interface
- **WebAssembly**: Browser-compatible builds

### Data Formats
- **Input**: Plain text, JSON, CSV, XML
- **Output**: JSON, CSV, Protocol Buffers
- **Models**: Binary formats for fast loading
- **Configuration**: YAML/JSON configuration files

## Language-Specific Features

### Dhivehi Script Handling
- **Thaana Unicode**: Complete Unicode range 0780-07B1 support
- **Normalization**: Proper text normalization for consistent processing
- **Direction Handling**: Right-to-left text processing considerations
- **Character Validation**: Dhivehi character set validation and filtering

### Linguistic Features
- **Morphological Analysis**: Advanced word structure analysis
- **Phonetic Processing**: Sound-based text analysis
- **Syllable Segmentation**: Break words into syllables
- **Grammar Patterns**: Recognition of Dhivehi grammatical structures

## Integration Capabilities

### Backward Compatibility
- **Python Bindings**: Allow Python code to use Go implementation
- **API Compatibility**: Maintain similar function signatures where possible
- **Migration Tools**: Automated migration from Python version

### Modern Integrations
- **Docker Support**: Containerized deployment
- **Kubernetes**: Cloud-native deployment options
- **Microservices**: Service mesh integration
- **Observability**: Metrics, tracing, and logging integration

---