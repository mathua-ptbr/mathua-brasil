# Erros de tipo I e II e poder estatístico

**Dois erros:** Um erro de tipo I rejeita uma hipótese nula verdadeira (um alarme falso, taxa $\alpha$); um erro de tipo II não rejeita uma hipótese nula falsa (uma detecção perdida, taxa $\beta$). O poder estatístico é $1 - \beta$, a chance de detectar um efeito real.

## Duas maneiras de errar

Os quatro resultados formam uma tabela: uma hipótese nula verdadeira é mantida corretamente ou rejeitada erroneamente, e uma hipótese nula falsa é detectada ou não. Reduzir o alfa diminui a região de alarme falso, mas, com uma amostra fixa, também amplia a região de detecção perdida, porque o limiar de rejeição se desloca.

## Resolvido: a troca em uma tabela

1. Teste com alfa = 0,05: 5 por cento das hipóteses nulas verdadeiras são rejeitadas, e um efeito real é detectado com o poder estatístico que o delineamento proporciona.
2. Aperte para alfa = 0,01: os alarmes falsos caem para 1 por cento, mas o valor crítico se desloca para fora e o poder estatístico diminui.
3. Aumente o tamanho da amostra: o erro padrão diminui, então o poder estatístico aumenta sem elevar o alfa.

## Poder estatístico e tamanho da amostra

O poder estatístico depende do tamanho de efeito, da variância, do tamanho da amostra e do alfa. A maneira usual de aumentá-lo é coletar mais dados, o que reduz o erro padrão e separa o efeito real do ruído. Vale a pena calcular o poder estatístico antes de um experimento: um estudo com poder insuficiente pode não detectar um efeito real e ainda assim parecer perfeitamente válido.
