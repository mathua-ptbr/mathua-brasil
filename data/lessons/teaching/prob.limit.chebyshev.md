# Desigualdade de Chebyshev

**Desigualdade de Chebyshev:** Para uma variável com média $\mu$ e desvio padrão $\sigma$, $P(|X - \mu| \ge k\sigma) \le 1/k^2$ para todo $k$ positivo.

## Uma cota a partir da variância

Aplique a desigualdade de Markov à variável não negativa $(X - \mu)^2$. Sua média é a variância $\sigma^2$, então a probabilidade de que ela atinja $k^2\sigma^2$ é no máximo $\sigma^2/(k^2\sigma^2) = 1/k^2$. Esse evento é exatamente o evento $|X - \mu| \ge k\sigma$, o que fornece a cota enunciada. Acrescentar o segundo momento ao ferramental afina o que apenas a média poderia dizer.

## Resolvido: dois desvios padrão

Com $k = 2$ a cota é $1/4$, então pelo menos três quartos da probabilidade estão dentro de dois desvios padrão da média, qualquer que seja a distribuição. Com $k = 4$ a cota é $1/16$, e com $k = 5$ é $1/25$. Na forma $P(|X - \mu| \ge d) \le \sigma^2/d^2$, a mesma desigualdade responde a perguntas formuladas nas unidades originais.

## Em direção à lei dos grandes números

Aplique a desigualdade à média amostral de $n$ variáveis independentes. A média amostral tem a mesma esperança e variância $\sigma^2/n$, então a probabilidade de que ela se afaste da média em mais de uma quantidade fixa é limitada por $\sigma^2/(n\varepsilon^2)$, que tende a zero. Essa é a lei fraca dos grandes números, e ela decorre da desigualdade de Chebyshev como sua primeira aplicação.
