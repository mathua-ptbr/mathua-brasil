# Poder de um teste de hipótese

Poder é a probabilidade de que um teste rejeite uma hipótese nula quando essa hipótese é falsa. Um teste com poder alto detecta um efeito real na maioria das vezes, enquanto um teste com poder baixo não o detecta e reporta ausência de evidência. O poder é, portanto, o complemento da probabilidade do erro de tipo II, e é a quantidade a ser planejada em um estudo antes que os dados sejam coletados.

## Poder e os dois erros

Um teste de hipótese pode falhar de duas maneiras. Um erro de tipo I rejeita uma hipótese nula verdadeira, e sua probabilidade é o nível de significância \(\alpha\). Um erro de tipo II não rejeita uma hipótese nula falsa, e sua probabilidade é \(\beta\). O poder é

\[
\text{poder} = 1 - \beta.
\]

As duas probabilidades de erro se compensam mutuamente. Diminuir \(\alpha\) torna um teste mais conservador, o que geralmente aumenta \(\beta\) e reduz o poder. Aumentar o tamanho da amostra é a maneira de melhorar ambos ao mesmo tempo, porque uma amostra maior estreita a distribuição amostral e separa mais claramente as hipóteses nula e alternativa.

O poder não é a probabilidade de que um resultado significativo seja verdadeiro. Essa é uma quantidade diferente e depende da probabilidade a priori de que a hipótese nula seja falsa. O poder é uma propriedade do teste e da alternativa, medida antes que qualquer dado seja obtido.

## Recuperando beta

A relação é simétrica nas duas quantidades. Dado o poder, a probabilidade do erro de tipo II é

\[
\beta = 1 - \text{poder}.
\]

Um teste com poder 0,80 tem 20 por cento de chance de não detectar um efeito real do tamanho para o qual foi planejado. Essa convenção é comum no planejamento do tamanho da amostra, mas é uma convenção e não uma lei. Um estudo com poder 0,80 ainda deixa de detectar um efeito real uma vez em cada cinco.

O complemento só tem significado quando a alternativa é especificada. O poder depende do tamanho do efeito e da variabilidade dos dados, então um único número sem sua alternativa é incompleto. Reportar o poder sempre significa reportar o tamanho do efeito e o tamanho da amostra que o produziram.

## Poder a partir de uma região crítica

Para um teste com uma região crítica conhecida, o poder é calculado sob a distribuição alternativa. Se o teste rejeita quando uma média amostral excede um valor crítico \(c\), e a média verdadeira é \(\mu_1\) com erro padrão \(SE\), então

\[
\text{poder} = P\left(Z > \frac{c - \mu_1}{SE}\right).
\]

A distância padronizada mede quão longe o valor crítico está da média verdadeira em unidades de erro padrão. Uma distância negativa significa que o valor crítico está abaixo da média verdadeira, então a rejeição é provável e o poder é alto. Uma distância positiva significa que o valor crítico está acima da média verdadeira, então a rejeição é improvável.

Uma pequena tabela de probabilidades da cauda da normal padrão é suficiente para os casos usados aqui: \(P(Z > -2) = 0{,}9772\), \(P(Z > -1) = 0{,}8413\) e \(P(Z > 0) = 0{,}5\). Esses valores mostram o padrão sem exigir uma tabela normal completa, e tornam visível a dependência da distância padronizada.
