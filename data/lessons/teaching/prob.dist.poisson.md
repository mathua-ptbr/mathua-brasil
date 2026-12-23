# A Distribuição de Poisson

Esta aula desenvolve a definição, o cálculo principal e a interpretação da ideia.

## Contando eventos raros

Uma variável aleatória de Poisson conta quantos eventos ocorrem em um intervalo fixo quando os eventos chegam de forma independente e a uma taxa média constante. A taxa é escrita $\lambda$, e é a contagem esperada em um intervalo.

A distribuição é apropriada para chamadas que chegam a uma central, decaimentos radioativos em um minuto ou erros de digitação em uma página. Não é apropriada quando os eventos se agrupam, porque o agrupamento faz com que uma chegada torne outra mais provável e quebra a independência que o modelo pressupõe.

O intervalo importa. Uma taxa de três eventos por hora torna-se uma taxa de um evento a cada vinte minutos, e o parâmetro deve corresponder ao intervalo sobre o qual a questão pergunta.

## A fórmula de Poisson

Para um número inteiro não negativo $k$,

$$P(X=k)=e^{-\lambda}\frac{\lambda^k}{k!}.$$

O fator $e^{-\lambda}$ normaliza as probabilidades de modo que elas somem um. O fator $\lambda^k$ cresce com a contagem, e $k!$ acaba crescendo mais rápido, e é por isso que a distribuição tem um pico e depois uma longa cauda à direita.

A média e a variância são ambas $\lambda$. Essa igualdade é uma verificação rápida de um modelo ajustado: dados cuja variância é muito maior que a média apresentam superdispersão e precisam de um modelo diferente.

## Trabalhando com a fórmula

Para encontrar $P(X=0)$, faça $k=0$. Como $0!=1$ e $\lambda^0=1$, o resultado é $e^{-\lambda}$. Para encontrar $P(X\le 1)$, some $P(X=0)$ e $P(X=1)$.

Para $\lambda$ grande, a distribuição é aproximadamente normal com média $\lambda$ e variância $\lambda$. A aproximação é melhor perto do centro do que nas caudas, e uma correção de continuidade a melhora quando uma contagem discreta é comparada com uma curva normal contínua.
