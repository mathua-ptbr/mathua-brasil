# Matrizes de transição

**Matriz de transição:** a matriz $P$ cuja entrada da linha $i$ e coluna $j$ é a probabilidade de passar do estado $i$ para o estado $j$, com cada linha somando um.

## Matrizes estocásticas por linhas

Uma matriz de transição é estocástica por linhas: suas entradas são não negativas e cada linha soma um. A linha soma um porque, a partir de um dado estado, a cadeia se move para algum lugar com probabilidade um. Matrizes desse tipo preservam a propriedade de ser um vetor de probabilidades, e é por isso que multiplicar uma distribuição pela matriz produz outra distribuição.

## Resolvido: um passo à frente

Uma cadeia começa com probabilidade um meio em cada estado, e do estado zero a chance de passar para o estado um é zero vírgula quatro, enquanto do estado um a chance de permanecer é zero vírgula oito. A probabilidade de estar no estado um após um passo é um meio vezes zero vírgula quatro mais um meio vezes zero vírgula oito, que é 0,6. A nova distribuição é a antiga multiplicada pela matriz.

## As potências dão probabilidades de vários passos

A entrada da linha $i$ e coluna $j$ da potência da matriz conta todas as rotas com essa quantidade de passos de $i$ até $j$, ponderadas por suas probabilidades. Somar sobre os estados intermediários é exatamente a multiplicação de matrizes. Assim, toda a estrutura de vários passos da cadeia está codificada nas potências de uma única matriz.
