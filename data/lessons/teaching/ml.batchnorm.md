# Normalização em Lote

**Normalização em lote (batch norm):** Para um minilote com média $\mu$ e variância $\sigma^2$, substitua cada ativação $x$ por $\hat{x} = (x-\mu)/\sqrt{\sigma^2+\epsilon}$ e, em seguida, aplique escala e deslocamento aprendíveis $y = \gamma\hat{x} + \beta$. Normalize primeiro, restaure a capacidade depois.

## Resolvido: normalizando um lote

Considere um lote de entrada de uma camada $[1, 3, 5]$ com $\gamma = 1$, $\beta = 0$:
1. Média: $\mu = (1+3+5)/3 = 3$.
2. Variância: $((1-3)^2 + 0 + (5-3)^2)/3 = 8/3 \approx 2,67$.
3. Padronize: $\hat{x} = ([1, 3, 5]-3)/\sqrt{2.67} \approx [-1,22; 0; 1,22]$, média 0, variância 1.

Assim, cada camada recebe entradas estáveis, independentemente de como os pesos anteriores se desviam: média 0 e variância 1, por construção, em todo lote.

## Resolvido: tempo de teste sem lotes

Considere a inferência em um único exemplo, em que as estatísticas do lote não existem:
1. Durante o treinamento, acompanhe as médias móveis de $\mu$ e $\sigma^2$ ao longo dos lotes.
2. No momento do teste, normalize com essas médias móveis congeladas, nunca com o lote de teste.
3. Mantenha os $\gamma, \beta$ aprendidos: a camada ainda escala e desloca, apenas com estatísticas populacionais.

Assim, a normalização em lote se comporta de maneira diferente nos modos de treino e teste: estatísticas do lote durante o treinamento, médias móveis na inferência; usar estatísticas do lote de teste vaza informação entre os exemplos.

## Quando a normalização estabiliza

Entradas padronizadas toleram taxas de aprendizado mais altas e domam a mudança de covariáveis interna: os gradientes nem explodem em ativações enormes nem desaparecem em ativações minúsculas. O par $\gamma, \beta$ garante que não haja perda de expressividade; com $\gamma = \sigma$ e $\beta = \mu$, a camada recupera a identidade.
