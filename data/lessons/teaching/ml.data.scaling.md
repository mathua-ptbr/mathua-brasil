# Escalonamento de atributos

**Padronização:** Substitua um atributo $x$ por $z = (x - \text{média})/\text{dp}$, usando a média e o desvio padrão dos dados de treino. O resultado tem média 0 e desvio padrão 1, de modo que atributos medidos em unidades diferentes se tornam comparáveis.

## Padronização e o escore z

O escore z indica quantos desvios padrão um valor está distante da média. Ele é afim, portanto preserva a forma da distribuição; ele não torna dados assimétricos normais. O escalonamento min-max para o intervalo de 0 a 1 é uma alternativa quando os limites importam mais do que a dispersão.

## Resolvido: padronizando três valores

Considere média 4 e desvio padrão 2.

1. $x = 10$ dá $(10 - 4)/2 = 3$.
2. $x = 4$ dá $(4 - 4)/2 = 0$.
3. $x = 2$ dá $(2 - 4)/2 = -1$.

## Por que atributos não escalonados distorcem a distância

Uma distância como a que o kNN e o k-médias usam soma diferenças ao quadrado entre atributos. Um atributo medido em milhares então domina um medido em décimos, de modo que o modelo efetivamente ignora o atributo de pequena escala. Ajuste a média e o desvio padrão apenas na partição de treino; usar o conjunto de dados inteiro vaza informação de teste para a transformação.
