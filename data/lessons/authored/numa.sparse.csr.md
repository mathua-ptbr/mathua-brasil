# Armazenamento comprimido por linhas esparsas

O armazenamento comprimido por linhas esparsas mantém os valores não nulos na ordem das linhas e registra onde cada linha começa. Ele elimina os zeros que um vetor denso armazenaria.

## Três vetores

O vetor de valores e o vetor de índices de coluna contêm, cada um, uma entrada por elemento não nulo. O vetor de ponteiros de linha contém uma entrada por linha mais uma.

## Acesso às linhas

A linha i ocupa a fatia semiaberta entre os ponteiros i e i+1. Ler uma linha é uma varredura contígua de dois vetores paralelos.

## Custo

O armazenamento é de \(2\,\mathrm{nnz}+n+1\) números em vez de \(mn\). O formato é vantajoso sempre que a matriz é suficientemente esparsa.

Para verificar sua compreensão, nomeie os três vetores, leia os ponteiros de linha e conte os números armazenados.

O armazenamento comprimido torna a estrutura de zeros explícita e os elementos não nulos contíguos.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância não se resolver, redesenhe-a com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
