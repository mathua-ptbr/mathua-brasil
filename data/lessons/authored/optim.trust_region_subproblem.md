# O subproblema da região de confiança

O subproblema da região de confiança minimiza um modelo quadrático dentro de uma bola. É um problema restrito pequeno que é resolvido a cada iteração externa. Sua solução ou está estritamente dentro da bola, onde é um minimizador irrestrito, ou está na fronteira, onde um multiplicador impõe o raio.

## Testando uma solução na fronteira

Uma solução na fronteira satisfaz a restrição da bola com igualdade. A condição de estacionariedade inclui o multiplicador vezes o ponto, então o gradiente do modelo deve ser paralelo ao ponto. Uma solução dentro da bola deve ter multiplicador nulo e gradiente do modelo nulo.

## Resolvendo um subproblema de duas variáveis

Para um modelo diagonal, o candidato interior é o minimizador irrestrito e o caso de fronteira se reduz a uma equação no multiplicador. Resolvê-la fornece o passo. Para um modelo geral, a mesma estrutura vale com uma decomposição espectral, e o multiplicador é encontrado por uma busca de raiz escalar.

## Encontrando o multiplicador

O multiplicador é não negativo e torna a matriz deslocada semidefinida positiva. Seu valor é o menor número que tanto mantém a curvatura deslocada não negativa quanto faz o passo caber no raio. Essa caracterização é o que torna o subproblema solucionável sem enumerar pontos da fronteira.

O subproblema da região de confiança é onde a curvatura e o raio se encontram. Seu multiplicador é o mesmo objeto de Lagrange da teoria com restrições, aplicado a uma única restrição quadrática de bola.
