# Métodos de diferenças finitas para problemas de contorno

As diferenças finitas substituem as derivadas por diferenças em uma malha. O problema de contorno se torna um sistema linear.

## Montar as equações da malha

Divida o intervalo em N subintervalos de largura h. Em cada ponto interior, substitua y duas linhas por pela diferença central de segunda ordem. O resultado é uma equação linear por ponto interior.

## Inserir os valores de contorno

O primeiro e o último valores da malha são conhecidos pelas condições de contorno. Mova esses termos conhecidos para o lado direito. As incógnitas interiores permanecem em um sistema tridiagonal.

## Resolver o sistema linear

O sistema tridiagonal é resolvido por eliminação ou por um algoritmo especializado. Os valores da solução aproximam y nos pontos da malha. A precisão melhora à medida que h é reduzido.

Uma resposta completa enuncia a relação governante, substitui os valores dados e lê o resultado na linguagem do problema. Quando um segundo método estiver disponível, compare os dois resultados antes de passar para a próxima questão. As três seções formam uma cadeia, e a sequência de prática pede uma família de cada seção para que o estudante mantenha conectados a definição, o cálculo e a interpretação.
