# O truque do kernel

## De produtos internos a kernels

A forma dual da máquina de vetores de suporte depende dos dados de treino apenas por meio de produtos internos entre pares de pontos. Um kernel substitui esse produto interno por uma função de similaridade calculada sem construir explicitamente o vetor de características transformado.

Isso permite que um método linear atue em um espaço de características de alta dimensão enquanto o custo computacional permanece no custo de calcular o kernel sobre as entradas originais.

## Kernels comuns

O kernel polinomial adiciona uma constante e eleva o produto interno a uma potência. O kernel de função de base radial depende da distância ao quadrado entre os pontos e de uma largura de banda, atribuindo grande similaridade a pontos próximos e pequena similaridade a pontos distantes.

Um kernel válido corresponde a um produto interno em algum espaço de características. A matriz de kernel deve ser simétrica e semidefinida positiva, que é a condição verificada pelo teorema de Mercer.

## Matrizes de kernel

Para n pontos de treino, a matriz de kernel tem uma entrada para cada par ordenado, de modo que contém n ao quadrado entradas. A simetria significa que apenas a diagonal e um dos triângulos precisam ser calculados, resultando em n vezes n mais um dividido por dois valores distintos.

Os métodos de kernel escalam mal quando n é muito grande porque a matriz cresce quadraticamente, razão pela qual aproximações como características aleatórias e o método de Nystrom são usados na prática.
