# Ensembles de empilhamento

## Modelos base

Um ensemble de empilhamento treina vários modelos base e combina suas previsões com um metamodelo. Os modelos base devem cometer tipos diferentes de erros para que a combinação acrescente informação.

O metamodelo é treinado com previsões fora da amostra (out-of-fold). Treiná-lo com previsões que os modelos base viram durante o ajuste vazaria informação.

## Metacaracterísticas

As metacaracterísticas são as previsões base. Um metamodelo linear as combina com pesos e um viés. A soma ponderada é a metaprevisão.

Os metapesos medem quanto cada modelo base contribui. Um peso positivo grande significa que a previsão base é útil na combinação.

## Comparando modelos

Um ensemble de empilhamento é útil quando prevê melhor do que o melhor modelo base. Compare os erros absolutos em dados separados para teste, não nos dados de treino.

Um ensemble mais complexo não é automaticamente melhor. Se o metamodelo sofrer sobreajuste, um modelo base simples pode vencer.

Uma verificação final é reescrever a resposta nas unidades e no contexto da pergunta original. Se o resultado for plausível e as unidades coincidirem, o cálculo está pronto.
