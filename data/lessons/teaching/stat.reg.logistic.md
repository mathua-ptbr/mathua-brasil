# Regressão logística para desfechos binários

A regressão logística para desfechos binários faz parte do currículo de estatística. Esta aula desenvolve a ideia em três seções, desde a imagem que a define, passando pelo cálculo principal, até a interpretação.

## Da Probabilidade ao Log-Odds

Um desfecho binário assume um de dois valores, de modo que uma reta de regressão simples não é adequada: ela pode prever probabilidades abaixo de zero ou acima de um. A regressão logística, em vez disso, modela o log-odds de sucesso como uma função linear dos preditores. Se p é a probabilidade de sucesso, as chances são p/(1-p) e o log-odds é ln(p/(1-p)). O modelo iguala esse log-odds a b0 + b1 x1 e termos adicionais para preditores extras.

A transformação inversa converte um escore linear z em uma probabilidade por meio da função sigmoide 1/(1+e^(-z)). Um escore zero dá probabilidade um meio, escores positivos grandes se aproximam de um e escores negativos grandes se aproximam de zero. Isso mantém toda probabilidade ajustada dentro do intervalo válido, preservando uma estrutura linear na escala do log-odds.

A razão de chances é a exponencial de um coeficiente. Se b1 é igual a 0,7, então aumentar x1 em uma unidade multiplica as chances por cerca de dois, mantendo os outros preditores fixos. Essa interpretação é a principal razão pela qual a regressão logística continua amplamente utilizada: os coeficientes descrevem mudanças nas chances, e não mudanças na própria probabilidade, e estas últimas dependem da probabilidade inicial.

## Ajuste do Modelo

A regressão logística geralmente é ajustada por máxima verossimilhança, e não por mínimos quadrados. A verossimilhança dos desfechos observados é o produto das probabilidades previstas para os sucessos e de um menos essas probabilidades para os fracassos. Maximizar o log da verossimilhança dá um problema côncavo com solução única quando os dados não estão separados, e métodos numéricos como Newton ou descida de gradiente encontram os coeficientes.

O modelo ajustado produz uma probabilidade para cada caso, e um limiar converte essa probabilidade em uma classe prevista. O limiar padrão de um meio é conveniente, mas não obrigatório. Em um problema de triagem médica, o custo de um caso não detectado pode justificar um limiar mais baixo, enquanto um filtro de spam pode preferir um mais alto. O limiar é uma regra de decisão, não um parâmetro estimado pela regressão.

A avaliação do modelo usa as mesmas ideias de outros classificadores: matrizes de confusão, sensibilidade, especificidade e a área sob a curva ROC. A calibração também é importante, porque um modelo pode ordenar bem os casos enquanto suas probabilidades são sistematicamente altas ou baixas demais. Um gráfico de confiabilidade compara probabilidades previstas com frequências observadas e revela esse tipo de erro.

## Interpretação dos Coeficientes

Cada coeficiente descreve a mudança no log-odds para um aumento de uma unidade em seu preditor, mantendo os demais constantes. A exponenciação converte essa mudança em uma razão de chances. Um coeficiente zero significa nenhuma associação na escala do log-odds, um coeficiente positivo significa chances maiores de sucesso e um coeficiente negativo significa chances menores. O sinal costuma ser mais robusto de interpretar do que o tamanho exato.

Como o modelo é não linear na probabilidade, uma mudança de uma unidade não produz uma mudança constante na probabilidade. O efeito é maior perto de uma probabilidade de um meio e menor perto dos extremos. Relatar um efeito marginal médio, ou o efeito em um valor representativo, costuma ser mais claro do que citar uma única mudança de probabilidade para todos os casos.

Preditores correlacionados complicam a interpretação da mesma forma que na regressão comum. Os coeficientes podem mudar substancialmente quando outro preditor é adicionado ou removido, e um erro padrão grande pode sinalizar colinearidade em vez de uma relação fraca. Padronizar os preditores ou examinar a estrutura de correlação antes do ajuste ajuda a evitar conclusões enganosas sobre quais variáveis importam.
