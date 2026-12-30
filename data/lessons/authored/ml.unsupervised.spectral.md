# Agrupamento espectral

## O vetor de Fiedler

O agrupamento espectral usa os autovetores de um laplaciano de grafo. O vetor de Fiedler é o autovetor associado ao segundo menor autovalor. Suas entradas fornecem uma imersão unidimensional dos vértices.

O sinal de cada entrada sugere um agrupamento. Entradas com o mesmo sinal tendem a pertencer juntas. O módulo mede quão fortemente um vértice pertence ao seu lado.

## Sinais e agrupamentos

Um agrupamento espectral simples atribui entradas negativas a um agrupamento e entradas positivas ao outro. O número de mudanças de sinal ao longo do grafo indica quão misturada é a partição.

A regra de sinal é uma heurística. Para mais de dois agrupamentos, vários autovetores são usados e os sinais são combinados.

## Cortes normalizados

O corte normalizado compara as arestas que atravessam uma partição com o volume total de arestas de cada lado. Um corte normalizado pequeno indica uma boa separação.

O vetor de Fiedler aproxima o corte normalizado mínimo. Essa aproximação é o motivo pelo qual o agrupamento espectral é rápido, mas nem sempre exato.

Uma verificação final é reescrever a resposta nas unidades e no contexto da pergunta original. Se o resultado for plausível e as unidades coincidirem, o cálculo está pronto.
