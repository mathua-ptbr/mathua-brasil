# O Teorema Central do Limite

**Teorema central do limite:** Se $X_1, \dots, X_n$ são independentes e identicamente distribuídas com média $\mu$ e variância finita $\sigma^2$, a soma padronizada $(S_n - n\mu)/(\sigma\sqrt{n})$ converge em distribuição para a normal padrão.

## Padronizando a soma

A soma $S_n$ tem média $n\mu$ e variância $n\sigma^2$, então subtrair a média e dividir pelo desvio padrão produz uma variável com média zero e variância um. O teorema diz que essa variável padronizada esquece a forma da distribuição original e se aproxima da normal padrão à medida que $n$ cresce. A média amostral é a mesma afirmação dividida por $n$, com variância $\sigma^2/n$.

## Resolvido: padronizando um valor

Tome cem variáveis independentes com média um e desvio padrão dois. A soma tem média cem e desvio padrão vinte. O valor cento e dez, portanto, padroniza-se para $(110 - 100)/20 = 0,5$, um escore $z$ de um meio. Tabelas da normal padrão então aproximam a probabilidade de que a soma seja no máximo esse valor.

## O que ele diz e o que não diz

O teorema trata da distribuição da soma padronizada, não dos valores brutos, e exige que a variância seja finita. Ele não diz nada sobre a rapidez da convergência; esse é o assunto do limite de Berry-Esseen, que usa o terceiro momento. Nem exige que as variáveis originais sejam normais, que é exatamente por isso que a distribuição normal aparece tão amplamente como limite.
