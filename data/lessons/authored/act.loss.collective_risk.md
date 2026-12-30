# Modelo de risco coletivo e distribuições compostas

O modelo de risco coletivo permite que o número de sinistros seja aleatório e independente das severidades dos sinistros. A perda agregada é uma distribuição composta $S=X_1+\dots+X_N$, em que $N$ é uma variável aleatória de frequência e os $X_i$ são severidades independentes. Diferentemente do modelo de risco individual, o número de apólices ou de oportunidades não é fixo. O modelo é o arcabouço padrão para sinistros agregados em seguros de danos e responsabilidade civil.

## Variância agregada composta a partir dos momentos de frequência e severidade

Seja $S=\sum_{i=1}^N X_i$ com $N$ independente das severidades $X_i$, que são identicamente distribuídas com média $\mu_X$ e variância $\sigma_X^2$. Condicionar em $N$ fornece $\mathrm{E}[S]=\mathrm{E}[N]\mu_X$. A lei da variância total fornece $\operatorname{Var}(S)=\mathrm{E}[N]\sigma_X^2+\operatorname{Var}(N)\mu_X^2$. Se $\mathrm{E}[N]=m_N$, $\operatorname{Var}(N)=v_N$, $\mathrm{E}[X]=m_X$ e $\operatorname{Var}(X)=v_X$, a variância é $m_N v_X+v_N m_X^2$. Com $m_N=5$, $v_N=8$, $m_X=2{,}000$ e $v_X=500{,}000$, a variância é $5(500{,}000)+8(4{,}000{,}000)=34{,}500{,}000$.

## Variância agregada composta Poisson-gama

Para frequência composta de Poisson $N\sim\text{Poisson}(\lambda)$ e severidade gama com forma $\alpha$ e escala $\theta$, $\mathrm{E}[N]=\operatorname{Var}(N)=\lambda$. A severidade gama tem média $\alpha\theta$ e variância $\alpha\theta^2$, de modo que seu segundo momento é $\mathrm{E}[X^2]=\alpha\theta^2+(\alpha\theta)^2=\alpha(\alpha+1)\theta^2$. A variância composta de Poisson simplifica-se para $\operatorname{Var}(S)=\lambda\mathrm{E}[X^2]=\lambda\alpha(\alpha+1)\theta^2$. Com $\lambda=3$, $\alpha=2$ e $\theta=500$, a variância é $3(2)(3)(250{,}000)=4{,}500{,}000$.

## Probabilidade de sinistros agregados nulos sob frequência de Poisson

A probabilidade de nenhum sinistro agregado é igual à probabilidade de que a contagem de sinistros seja zero quando toda severidade é estritamente positiva, logo $\Pr(S=0)=\Pr(N=0)$. Para frequência de Poisson com média $\lambda$, isso é $e^{-\lambda}$; para uma carteira de $n$ unidades independentes seguradas por Poisson, cada uma com média $\lambda$, a frequência total é Poisson com média $n\lambda$ e $\Pr(S=0)=e^{-n\lambda}$. Com $n=20$ unidades e $\lambda=0.02$, $\Pr(S=0)=e^{-0.4}=0.670320$. Essa probabilidade é útil para descontos por ausência de sinistros, reservas e camadas de stop-loss agregado.

## Definição e notação

No modelo de risco coletivo, a perda agregada é $S=\sum_{i=1}^N X_i$, em que $N$ é uma variável aleatória de frequência com valores inteiros não negativos, independente das severidades i.i.d. $X_i$. Se $\mathrm{E}[N]=m_N$, $\operatorname{Var}(N)=v_N$, $\mathrm{E}[X]=m_X$ e $\operatorname{Var}(X)=v_X$, então $\mathrm{E}[S]=m_Nm_X$ e $\operatorname{Var}(S)=m_Nv_X+v_Nm_X^2$. Para $N\sim\text{Poisson}(\lambda)$, $\mathrm{E}[S]=\lambda m_X$ e $\operatorname{Var}(S)=\lambda\mathrm{E}[X^2]$. Para severidades não negativas sem massa em zero, $\Pr(S=0)=\Pr(N=0)$.

## Hipóteses e escopo

- A contagem de sinistros $N$ é independente das severidades individuais dos sinistros $X_i$ e, condicionada a $N$, as severidades são i.i.d.
- A frequência $N$ é uma variável aleatória inteira não negativa com média e variância finitas, e as severidades têm primeiro e segundo momentos finitos quando se usa a variância.
- A perda agregada soma os valores individuais dos sinistros sem limite por sinistro, a menos que se use uma variável de severidade truncada.
- As severidades são não negativas, de modo que $S=0$ ocorre exatamente quando $N=0$; sinistros com severidade zero poderiam alterar a probabilidade de zero.

## Dedução

Usando a esperança iterada, $\mathrm{E}[S]=\mathrm{E}[\mathrm{E}[S\mid N]]=\mathrm{E}[N\mu_X]=\mu_X\mathrm{E}[N]$. Para a variância, condicione em $N$: $\operatorname{Var}(S\mid N)=N\sigma_X^2$ e $\mathrm{E}[S\mid N]=N\mu_X$. A lei da variância total fornece $\operatorname{Var}(S)=\mathrm{E}[N\sigma_X^2]+\operatorname{Var}(N\mu_X)=\sigma_X^2\mathrm{E}[N]+\mu_X^2\operatorname{Var}(N)$. Para frequência de Poisson, $\mathrm{E}[N]=\operatorname{Var}(N)=\lambda$, logo $\operatorname{Var}(S)=\lambda(\sigma_X^2+\mu_X^2)=\lambda\mathrm{E}[X^2]$. Se as severidades são gama com média $\alpha\theta$ e variância $\alpha\theta^2$, então $\mathrm{E}[X^2]=\alpha\theta^2+\alpha^2\theta^2=\alpha(\alpha+1)\theta^2$. Quando as severidades são estritamente positivas, $S=0$ exige $N=0$, de modo que as probabilidades são iguais.

## Exemplo resolvido

Considere um modelo de risco coletivo com média de frequência $m_N=5$, variância de frequência $v_N=8$, média de severidade $m_X=2{,}000$ e variância de severidade $v_X=500{,}000$. A perda agregada esperada é $5(2{,}000)=10{,}000$. A variância é $m_Nv_X+v_Nm_X^2=5(500{,}000)+8(4{,}000{,}000)=2{,}500{,}000+32{,}000{,}000=34{,}500{,}000$. Para um modelo composto de Poisson com $\lambda=3$, severidade gama com forma $\alpha=2$ e escala $\theta=500$, a variância é $3(2)(3)(250{,}000)=4{,}500{,}000$. Para $n=20$ unidades independentes de Poisson com $\lambda=0.02$ cada, a taxa total é 0,40, logo $\Pr(S=0)=e^{-0.40}=0.670320$.

## Contraexemplo

Se a frequência e a severidade dos sinistros forem dependentes, condicionar em $N$ deixa de fornecer $\mathrm{E}[S\mid N]=N\mu_X$ com $\mu_X$ constante. Suponha que os sinistros sejam mais frequentes em anos de catástrofe e também maiores; então $N$ e $X_i$ estão positivamente associados, e a fórmula $\mathrm{E}[S]=\mathrm{E}[N]\mu_X$ subestima a perda esperada. Outra falha é aplicar a fórmula da variância composta de Poisson a uma frequência com sobredispersão, como a binomial negativa, sem substituir $\lambda$ pela variância da frequência. Para a binomial negativa com média $\lambda$, a variância excede $\lambda$, de modo que $\operatorname{Var}(S)$ inclui um termo extra $\operatorname{Var}(N)\mu_X^2$.

## Erro comum

Um erro comum é confundir a variância do modelo coletivo com a variância do risco individual de carteira fixa, omitindo o termo de variância da frequência $\operatorname{Var}(N)\mu_X^2$. Outro erro é usar $\mathrm{E}[N]\mathrm{E}[X^2]$ como variância para frequência arbitrária; essa expressão só é igual à variância quando $\mathrm{E}[N]=\operatorname{Var}(N)$, como no caso de Poisson. Por fim, supor que $\Pr(S=0)=e^{-\mathrm{E}[N]}$ para qualquer frequência é incorreto: essa é a probabilidade de zero de Poisson, enquanto para frequência binomial $\Pr(S=0)=(1-q)^n$ e para a binomial negativa é $(1+\theta)^{-\alpha}$.

## Conceitos relacionados

Esta aula baseia-se em Distribuições de frequência e severidade de sinistros e na Lei da esperança total. Ela fornece a base para Aditividade e afinamento do composto de Poisson, Credibilidade clássica de flutuação limitada e Medida de capital pelo quantil de Valor em Risco.
