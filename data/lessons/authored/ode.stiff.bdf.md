# Fórmulas de diferenciação regressiva

As fórmulas de diferenciação regressiva ajustam um polinômio aos valores anteriores e impõem a derivada no novo instante. A família é implícita e inclui métodos que permanecem estáveis em problemas rígidos.

## Construção

Um polinômio é interpolado pelo novo valor e por vários valores anteriores. Sua derivada no novo instante é igualada ao lado direito, o que produz uma equação implícita por passo.

## Primeira e segunda ordem

A fórmula de primeira ordem é o método de Euler regressivo. A fórmula de segunda ordem usa os três últimos valores e ainda é A-estável, razão pela qual é o método mais usado em solucionadores para problemas rígidos.

## Limites de estabilidade

As fórmulas de ordem superior perdem a A-estabilidade, e a família é zero-estável apenas até a ordem seis. Além dessa ordem o método é instável em princípio, de modo que um solucionador prático para na ordem cinco.

Para verificar seu entendimento, interpole os valores anteriores, identifique o BDF1 e indique o limite de ordem.

O BDF troca a grande região de estabilidade dos métodos de um passo por ordem mais alta, ao custo de um histórico de valores anteriores.
