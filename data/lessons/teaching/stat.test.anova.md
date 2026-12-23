# ANOVA de um fator

**ANOVA de um fator:** Compare as médias de $k$ grupos dividindo a variação total em uma parte entre grupos e uma parte dentro dos grupos. A estatística de teste é $F = \mathrm{MSB}/\mathrm{MSW}$, em que cada quadrado médio é uma soma de quadrados dividida pelos seus graus de liberdade.

## Comparando várias médias ao mesmo tempo

Executar muitos testes t pareados infla a chance de um falso positivo. A ANOVA faz uma única pergunta: a variação entre as médias dos grupos é maior que a variação dentro dos grupos? Se os grupos são todos amostras da mesma população, ambos os quadrados médios estimam a mesma variância e F fica próximo de 1.

## Resolvido: três grupos

1. Os grupos 1, 3; 3, 5; 5, 7 têm médias 2, 4, 6 e média geral 4.
2. Entre grupos: $2(2-4)^2 + 2(4-4)^2 + 2(6-4)^2 = 16$ com 2 graus de liberdade, então MSB = 8.
3. Dentro dos grupos: cada grupo contribui com 2, então SSW = 6 com 3 graus de liberdade, MSW = 2, e $F = 8/2 = 4$.

## A razão F

F próximo de 1 significa que a dispersão entre os grupos é o que o acaso sozinho produziria; F grande significa que as médias dos grupos estão mais distantes do que o ruído dentro dos grupos explica. A distribuição F depende de ambos os graus de liberdade, $k - 1$ e $N - k$. Um F significativo diz que ao menos uma média difere, mas não qual delas, então comparações de acompanhamento são necessárias.
