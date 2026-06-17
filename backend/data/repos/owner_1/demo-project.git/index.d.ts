// TypeScript 类型定义

interface Token {
  type: string;
  value: string;
}

interface ASTNode {
  type: string;
  value?: string;
  params?: ASTNode[];
  body?: ASTNode[];
  name?: string;
}

type CompilerFunction = (input: string) => string;

export type { Token, ASTNode, CompilerFunction };
