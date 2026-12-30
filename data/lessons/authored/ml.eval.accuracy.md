# Acurácia

## A fração correta

A acurácia é a fração de previsões que o modelo acertou:

\[
\frac{\text{verdadeiros positivos} + \text{verdadeiros negativos}}{\text{todos os casos}}.
\]

Com 40 verdadeiros positivos, 50 verdadeiros negativos e 10 erros de cada tipo, a acurácia é 90 sobre 110, o que dá aproximadamente 82 por cento.

É a primeira métrica a ser calculada e raramente aquela pela qual se decide.

## O que a acurácia esconde

A acurácia trata os dois tipos de erro como igualmente custosos, o que geralmente é falso. Um teste para uma doença rara que sempre diz não é muito acurado e completamente inútil, porque os erros que comete estão todos na classe que importa.

O mesmo problema aritmético aparece sempre que as classes são desbalanceadas: a classe majoritária domina a contagem, então um modelo que ignora a minoria ainda pode obter uma boa pontuação.

## Quando a acurácia é a métrica errada

A acurácia é o resumo adequado quando as classes são balanceadas e os dois erros custam aproximadamente o mesmo, o que ocorre em muitos problemas de classificação bem formulados e em quase nenhum dos interessantes.

Quando não é o caso, precisão e revocação separam os dois tipos de erro e permitem que a escolha seja feita deliberadamente, em vez de por padrão.
