# Forma Canônica de Jordan

**Forma de Jordan:** Toda matriz complexa é semelhante à forma de Jordan em blocos diagonais: autovalores na diagonal, uns na superdiagonal dentro de cada bloco. Os tamanhos dos blocos codificam a diferença entre a multiplicidade algébrica e a geométrica.

## Resolvido: [[2,1],[0,2]] é um bloco

Inspecione diretamente:
1. Autovalor 2 (raiz dupla do polinômio característico).
2. Apenas uma direção de autovetor (o posto de $A - 2I$ é 1).
3. Logo, um único bloco $2 \times 2$: um bloco de Jordan, já na forma de Jordan.

Assim, uma matriz defectiva mostra sua estrutura de blocos à primeira vista: autovalor repetido, autovetores de menos.

## Resolvido: contando blocos em uma 3x3 diagonalizável

Se for diagonalizável:
1. Todo bloco é $1 \times 1$ (nenhum bloco não trivial é possível).
2. Três entradas na diagonal significam três blocos.
3. Logo, a contagem de blocos é igual à soma das multiplicidades geométricas: fornecimento completo de autovetores.

Assim, a diagonalizabilidade é o caso em que todos os blocos são triviais; qualquer outra coisa sinaliza defectividade.

## Polinômio minimal

O maior tamanho de bloco para $\lambda$ é o seu expoente no polinômio minimal. Os tamanhos dos blocos determinam o polinômio exatamente; não existe invariante mais fino.
