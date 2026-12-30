# Integrando até o Infinito

**Integral imprópria:** uma integral cujo intervalo é infinito ou cujo integrando se torna ilimitado, que deve ser tratada por uma mudança de variável ou uma regra especial em vez de um truncamento ingênuo.

## Intervalos infinitos

Uma regra de quadratura finita não consegue amostrar um intervalo infinito. Uma abordagem padrão mapeia o intervalo infinito para um intervalo finito por meio de uma mudança de variável, como a substituição pela tangente, e então aplica uma regra comum no intervalo finito. Alternativamente, uma regra do tipo Gauss com pesos de Laguerre ou Hermite absorve o decaimento do integrando nos próprios pesos.

## Resolvido: o perigo do truncamento

Truncar um intervalo infinito e ignorar a cauda é tentador porque é fácil, mas um integrando que decai lentamente pode deixar um erro grande e silencioso além do corte. Dobrar o corte então quase não melhora a resposta, e não há maneira fácil de saber quanto foi perdido. Uma substituição elimina o chute e fornece uma regra com um limite de erro real.

## Integrandos ilimitados

Uma integral imprópria do segundo tipo tem um integrando que explode em um ponto dentro ou na borda do intervalo, o que é uma dificuldade diferente de um intervalo infinito. Uma substituição que remove a singularidade a transforma em um integrando limitado que uma regra comum consegue tratar. Não sendo possível, uma regra com nós concentrados em direção ao ponto singular pode capturar o comportamento diretamente.
