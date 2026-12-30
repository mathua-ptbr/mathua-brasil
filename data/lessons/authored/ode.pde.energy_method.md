# Métodos de energia para equações parabólicas

Multiplicar uma equação parabólica pela sua própria solução e integrar por partes produz uma energia que não pode aumentar. A estimativa é a prova padrão de que a equação do calor suaviza os dados e esquece sua condição inicial.

## Multiplicar e integrar

Para u_t = u_xx, multiplique por u e integre sobre o domínio. O produto u u_t é metade da derivada temporal de u ao quadrado, e u u_xx é um divergente menos o quadrado do gradiente.

## Termos de fronteira

Uma condição de Dirichlet faz o termo de fronteira se anular porque a solução é fixada ali. Uma condição de Neumann faz a derivada normal se anular. De qualquer forma, a fronteira não contribui com nenhum termo positivo, o que transforma a identidade em uma inequação.

## A estimativa de decaimento

A energia decresce a uma taxa igual à integral de Dirichlet do gradiente. Uma desigualdade de Poincaré limita essa integral inferiormente por uma constante vezes a energia, de modo que a energia decai exponencialmente e a solução é única.

Para verificar seu entendimento, multiplique a equação pela solução, aplique o teorema da divergência e aplique a desigualdade de Poincaré.

A identidade de energia transforma uma equação diferencial parcial em uma inequação sobre um único escalar, e a inequação geralmente é suficiente para provar a unicidade.
