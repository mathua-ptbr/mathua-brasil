# Coloração por Listas

**Coloração por listas:** Cada vértice recebe uma lista de cores permitidas, e uma coloração por listas escolhe uma cor de cada lista de modo que vértices adjacentes tenham cores diferentes. Um grafo é $k$-escolhível quando toda atribuição de listas de tamanho $k$ admite uma coloração por listas. O número cromático por listas $\chi_\ell(G)$ é o menor $k$ com essa propriedade.

## Cores escolhidas a partir de listas

A coloração por listas é uma generalização da coloração comum: dar a todos os vértices a mesma lista de $k$ cores recupera uma $k$-coloração. As listas podem ser diferentes, o que torna o problema mais difícil. Um grafo que é $k$-colorível não precisa ser $k$-escolhível, logo $\chi_\ell(G) \ge \chi(G)$.

## Resolvido: ciclos pares e ímpares

1. Um ciclo par é 2-escolhível: colorimos a partir de um vértice e seguimos adiante, evitando a cor anterior, e o comprimento par fecha de forma consistente.
2. Um ciclo ímpar não é 2-escolhível; no pior caso, são necessárias três cores.
3. Um caminho é 2-escolhível: colorimos a partir de uma extremidade, e cada vértice seguinte tem no máximo uma cor proibida.
4. Grafos bipartidos completos podem exigir mais cores do que seu número cromático, de modo que a escolhabilidade é genuinamente mais forte.

## Escolhabilidade versus número cromático

A diferença entre $\chi$ e $\chi_\ell$ pode ser arbitrariamente grande: grafos bipartidos podem ter número cromático por listas arbitrariamente alto. A versão por listas do teorema de Brooks afirma que $\chi_\ell \le \Delta + 1$ para grafos conexos que não são completos nem ciclos ímpares, o que coincide com o limite comum. A coloração por listas é o modelo adequado quando cada item tem seu próprio conjunto de posições permitidas, como na atribuição de canais.
