# Desigualdade de Markov

**Desigualdade de Markov:** Se $X$ é não negativa, então $P(X \ge a) \le E[X]/a$ para todo $a$ positivo.

## Uma cota a partir da média

No evento em que $X$ é pelo menos $a$, a própria variável é pelo menos $a$, então sua contribuição para a esperança é pelo menos $a$ vezes a probabilidade desse evento. Como o restante da esperança é não negativo, a esperança total é pelo menos essa contribuição. Dividindo por $a$, obtém-se a cota. Apenas a não negatividade e uma média finita são necessárias.

## Resolvido: uma aplicação

Uma variável não negativa tem média dez. A desigualdade de Markov limita $P(X \ge 25)$ por $10/25 = 0,4$. A cota é válida para toda distribuição com essa média, o que a torna uma estimativa inicial útil quando a forma é desconhecida. Ela é a ancestral das cotas de segundo momento, como a desigualdade de Chebyshev.

## Por que ela é frouxa

A desigualdade de Markov ignora tudo, exceto a média, então não pode ser exata para todas as distribuições ao mesmo tempo. Para uma variável que é frequentemente zero e ocasionalmente grande, a cota pode ficar próxima da verdade; para uma variável concentrada perto de sua média, ela é generosa demais. Seu valor não está na precisão, mas na universalidade, e ela é o primeiro passo de muitas desigualdades mais fortes.
