# Classificação multiclasse

## Redução a problemas binários

A estratégia um-contra-todos treina um classificador binário por classe, cada um separando aquela classe de todas as outras. Um problema com k classes, portanto, precisa de k classificadores.

A estratégia um-contra-um treina um classificador para cada par de classes. O número de pares é k vezes k menos um dividido por dois, e uma votação combina suas previsões.

## Modelos multiclasse diretos

Um modelo softmax produz uma pontuação por classe e converte as pontuações em probabilidades que somam um. O treinamento minimiza a entropia cruzada entre a distribuição prevista e a classe verdadeira.

Para n exemplos e k classes, a matriz de pontuações tem n vezes k entradas, e o rótulo previsto é a coluna com a maior pontuação em cada linha.

## Avaliação

A acurácia sozinha pode esconder um desempenho ruim em classes raras. Uma matriz de confusão registra as contagens para cada par de classe verdadeira e prevista, e a precisão e a revocação por classe são lidas em suas linhas e colunas.

A média macro trata todas as classes igualmente, enquanto a média micro pondera cada classe pelo seu número de exemplos. As duas coincidem apenas quando as classes estão balanceadas.
