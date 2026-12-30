# Bagging e Florestas Aleatórias

**Bagging:** Treine muitas cópias de um modelo em amostras bootstrap dos dados de treino e faça a média das suas previsões. As **florestas aleatórias** acrescentam um subconjunto aleatório de atributos em cada divisão, o que descorrelaciona ainda mais as árvores.

## Muitas árvores, com média

Uma única árvore profunda tem viés baixo e variância alta: pequenas mudanças nos dados deslocam as divisões e as previsões. Fazer a média de muitas dessas árvores mantém o viés baixo e cancela parte da variância, desde que os erros das árvores não sejam perfeitamente correlacionados.

## Resolvido: cancelamento de variância

1. Tome $B$ árvores, cada uma com variância de previsão $v$ e correlação dois a dois $\rho$.
2. A variância da média delas é $\rho v + (1-\rho)v/B$.
3. À medida que $B$ cresce, o segundo termo desaparece, mas o primeiro permanece, de modo que descorrelacionar as árvores importa mais do que acrescentar mais árvores.

## Florestas aleatórias e boosting

Uma floresta aleatória é bagging mais subamostragem de atributos, e é treinada em paralelo. O boosting é sequencial: cada novo aprendiz fraco ajusta os erros residuais do ensemble atual, o que reduz o viés em vez de apenas a variância. O bagging é a opção padrão mais segura em dados ruidosos; o boosting costuma vencer em dados tabulares limpos, mas exige taxas de aprendizado e validação cuidadosas.
