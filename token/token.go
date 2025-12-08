package token

type TokenType string  // we can also change the string to different types like int and byte for better performance

type Token struct{
	Type TokenType
	Literal string
}

const (
  ILLEGAL = "ILLEGAL" //used for the Tokens we don't know
  EOF = "EOF"  // used for END OF FILE
  
	// Identifiers + literals
  IDENT = "IDENT" // add, foobar, x, y, ...
  INT = "INT" // 1343456
  
	// Operators
  ASSIGN = "="
  PLUS = "+"
  
	// Delimiters
  COMMA = ","
  SEMICOLON = ";"
  LPAREN = "("
  RPAREN = ")"
  LBRACE = "{"
  RBRACE = "}"

  // Keywords
  FUNCTION = "FUNCTION"
  LET = "LET"
)
