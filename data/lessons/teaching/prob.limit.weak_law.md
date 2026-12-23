# A Lei Fraca dos Grandes Números

**Lei fraca dos grandes números:** para observações independentes com média $\mu$ e variância finita, a média amostral converge em probabilidade para $\mu$.

## Convergência em probabilidade

A média amostral converge em probabilidade para a média populacional quando, para todo $\varepsilon$ positivo, a probabilidade de que as duas difiram em mais de $\varepsilon$ tende a zero. Esta é uma afirmação sobre a chance decrescente de um afastamento, e não sobre qualquer sequência única de médias se estabilizando. A palavra fraca a distingue da convergência quase certa, mais forte, da lei forte.

## Resolvido: o limite de Chebyshev

A média amostral de $n$ observações independentes tem a média populacional e variância $\sigma^2/n$. A desigualdade de Chebyshev limita a chance de um afastamento de pelo menos $\varepsilon$ por $\sigma^2/(n\varepsilon^2)$. Com desvio padrão dois, cem observações e um limiar de um, o limite é $4/100 = 0,04$, e ele continua a diminuir conforme a amostra cresce.

## Fraca versus forte

A convergência quase certa é estritamente mais forte que a convergência em probabilidade: a lei forte implica a lei fraca, e existem sequências que convergem em probabilidade sem convergir quase certamente. A lei fraca precisa apenas de variância finita para a prova por Chebyshev, enquanto a lei forte vale sob média finita. Saber qual modo um resultado utiliza é o que indica quão forte a hipótese precisa ser.
