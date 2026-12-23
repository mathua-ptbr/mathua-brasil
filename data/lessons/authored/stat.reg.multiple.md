# Regressão múltipla

A regressão múltipla prevê uma resposta a partir de várias variáveis explicativas ao mesmo tempo. Cada preditor tem seu próprio coeficiente, e o coeficiente descreve a mudança na resposta prevista quando esse preditor aumenta em uma unidade enquanto os demais são mantidos fixos. O modelo continua linear nos coeficientes, mesmo que possa usar várias variáveis.

## O valor ajustado

O modelo ajustado é

\[
\hat{y} = b_0 + b_1 x_1 + b_2 x_2 + \cdots + b_k x_k.
\]

O intercepto \(b_0\) é a resposta prevista quando todos os preditores são zero. Esse valor às vezes tem significado e às vezes está fora do intervalo dos dados, por isso deve ser lido com cuidado. Cada coeficiente angular \(b_j\) é o efeito parcial de \(x_j\), mantendo os outros preditores constantes.

A substituição é a operação básica. Para um modelo \(\hat{y} = 12 + 3x_1 - 2x_2\), a previsão em \(x_1 = 4\) e \(x_2 = 5\) é \(12 + 12 - 10 = 14\). A aritmética é comum, mas a interpretação depende de os preditores serem medidos em suas próprias escalas.

O sinal de um coeficiente não é o mesmo que o sinal de uma correlação simples. Um preditor pode ter coeficiente angular positivo no modelo múltiplo e uma correlação bruta negativa, porque os outros preditores absorvem parte de sua variação. Essa inversão é uma das razões pelas quais a regressão múltipla não é apenas um empilhamento de regressões simples separadas.

## Resíduos

O resíduo de uma observação é

\[
e = y - \hat{y}.
\]

É a parte da resposta que o modelo não explicou. Um resíduo positivo significa que o valor observado está acima da previsão, e um resíduo negativo significa que está abaixo. Os resíduos são a matéria-prima de todo diagnóstico de regressão, desde o gráfico de resíduos até o erro padrão da estimativa.

Os resíduos devem ser plotados em função dos valores ajustados e em função de cada preditor. Um padrão no gráfico sugere que a forma linear está deixando algo de fora, como curvatura ou interação. Um formato de leque sugere que a variância muda com o valor ajustado, o que viola a suposição usual de variância constante.

A soma dos resíduos é zero quando o modelo inclui um intercepto e é ajustado por mínimos quadrados. Essa identidade é consequência das equações normais, não uma suposição adicional. Isso também significa que os resíduos não são independentes, pois um fica determinado pelos outros.

## R-quadrado ajustado

Adicionar preditores a uma regressão só pode aumentar o \(R^2\), mesmo quando os novos preditores são ruído. A versão ajustada penaliza essa adição:

\[
R^2_{\text{adj}} = 1 - (1-R^2)\frac{n-1}{n-k-1},
\]

em que \(n\) é o número de observações e \(k\) é o número de preditores. A fração é maior que um quando \(k > 0\), então o valor ajustado é menor que o \(R^2\) comum.

A penalidade cresce à medida que \(k\) se aproxima de \(n-1\), e a fórmula é indefinida quando \(n-k-1 = 0\). Um modelo com tantos preditores quanto observações pode ajustar os dados perfeitamente e não diz nada sobre uma nova observação, e é por isso que a medida ajustada rejeita esse caso.

O \(R^2\) ajustado é útil para comparar modelos com números diferentes de preditores sobre os mesmos dados. Não é uma medida de importância causal e não substitui uma análise de resíduos. Um valor ajustado alto com um gráfico de resíduos padronizado ainda é um modelo ao qual falta estrutura.
