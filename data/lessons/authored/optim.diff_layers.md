# Camadas diferenciáveis

Uma camada diferenciável é um bloco de construção cuja saída é definida por uma otimização ou por um ponto fixo, e não por uma fórmula explícita. A camada é treinada de ponta a ponta porque sua derivada está disponível.

## Construção

A camada enuncia um problema interno cujos dados dependem da entrada. A passagem direta o resolve, e a passagem reversa diferencia a solução por meio das condições de otimalidade.

## Os exemplos

Codificação esparsa, projeção sobre um conjunto convexo e modelos de equilíbrio são todos camadas diferenciáveis. Uma camada de projeção é um problema de programação quadrática cuja derivada é um sistema linear sobre o conjunto ativo.

## A restrição de projeto

O problema interno deve ser estritamente convexo ou, de outro modo, ter solução única, porque uma solução não única não tem derivada bem definida. A regularização é o que torna a camada bem posta.

Para verificar sua compreensão, defina um problema interno, nomeie a codificação esparsa e exija unicidade.

Uma camada diferenciável é uma otimização embutida em uma rede, e a unicidade de sua solução interna é a condição que a torna treinável.
