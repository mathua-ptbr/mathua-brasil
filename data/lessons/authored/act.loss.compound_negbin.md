# Mistura Poisson-gama e binomial negativa composta

O modelo binomial negativo composto surge quando a frequência de sinistros de Poisson é misturada com uma taxa aleatória com distribuição gama. A frequência binomial negativa resultante tem variância maior que sua média, capturando a sobredispersão em relação à Poisson. Misturar Poisson com gama é o mecanismo bayesiano conjugado por trás da distribuição binomial negativa, e ele se estende naturalmente aos momentos de perda agregada e às probabilidades de zero sinistros.

## Variância da frequência mista Poisson-gama

Seja $\Lambda$ com distribuição gama de forma $\alpha>0$ e escala $\theta>0$, de modo que $\mathrm{E}[\Lambda]=\alpha\theta$ e $\operatorname{Var}(\Lambda)=\alpha\theta^2$. Condicional a $\Lambda=\lambda$, o número de sinistros $N$ é Poisson com média $\lambda$. Pela lei da esperança total, $\mathrm{E}[N]=\mathrm{E}[\Lambda]=\alpha\theta$. Pela lei da variância total, $\operatorname{Var}(N)=\mathrm{E}[\Lambda]+\operatorname{Var}(\Lambda)=\alpha\theta+\alpha\theta^2=\alpha\theta(1+\theta)$. Com $\alpha=5$ e $\theta=0,4$, a média é 2 e a variância é $5(0,4)(1,4)=2,8$, excedendo a média em 0,8.

## Variância agregada sob frequência binomial negativa composta

Para a perda agregada $S=\sum_{i=1}^N X_i$ com severidade independente de média $\mu$ e variância $\sigma^2$, a lei da variância total usa a média da frequência $m=\alpha\theta$ e a variância da frequência $v=\alpha\theta(1+\theta)$: $\operatorname{Var}(S)=m\sigma^2+v\mu^2=\alpha\theta\sigma^2+\alpha\theta(1+\theta)\mu^2$. Com $\alpha=5$, $\theta=0,4$, $\mu=1.000$ e $\sigma=500$, isso é $2(250.000)+2,8(1.000.000)=500.000+2.800.000=3.300.000$. O termo extra de variância da frequência em comparação com a Poisson composta é $\alpha\theta^2\mu^2$.

## Probabilidade de zero sinistros sob mistura Poisson-gama

As probabilidades de zero sinistros decorrem de calcular a média da probabilidade de zero da Poisson sobre a distribuição de mistura gama: $\Pr(N=0)=\mathrm{E}[e^{-\Lambda}]=(1+\theta)^{-\alpha}$ usando a transformada de Laplace da gama. Com $\alpha=3$ e $\theta=0,5$, $\Pr(N=0)=1,5^{-3}=1/3,375=0,296296$. Essa probabilidade é geralmente maior que o valor de Poisson $e^{-\alpha\theta}=e^{-1,5}=0,223130$ porque a mistura gama coloca probabilidade em taxas pequenas de $\Lambda$, produzindo mais períodos de zero sinistros, bem como mais períodos de muitos sinistros.

## Definição e notação

Na mistura Poisson-gama, $\Lambda\sim\text{Gamma}(\alpha,\text{escala }\theta)$ com média $\alpha\theta$ e variância $\alpha\theta^2$, e $N\mid\Lambda\sim\text{Poisson}(\Lambda)$. Então $N$ tem distribuição binomial negativa com $\mathrm{E}[N]=\alpha\theta$ e $\operatorname{Var}(N)=\alpha\theta(1+\theta)$, e $\Pr(N=0)=(1+\theta)^{-\alpha}$. Para a perda agregada $S=\sum_{i=1}^N X_i$ com severidade independente de média $\mu$ e variância $\sigma^2$, $\mathrm{E}[S]=\alpha\theta\mu$ e $\operatorname{Var}(S)=\alpha\theta\sigma^2+\alpha\theta(1+\theta)\mu^2$. Os parâmetros devem satisfazer $\alpha>0$ e $\theta>0$; a parametrização por escala fixa as fórmulas de variância acima.

## Hipóteses e escopo

- A variável de mistura $\Lambda$ segue uma distribuição gama com forma positiva $\alpha$ e escala $\theta$, e condicional a $\Lambda$ o número de sinistros é Poisson com média $\Lambda$.
- Dado o número de sinistros, as severidades individuais são i.i.d. e independentes da contagem, com primeiro e segundo momentos finitos quando a variância é calculada.
- A distribuição de mistura gama é a priori conjugada para uma taxa de Poisson, o que torna exata a distribuição marginal binomial negativa.
- A probabilidade de zero sinistros é igual a $(1+\theta)^{-\alpha}$ sob a parametrização por escala; uma parametrização por taxa troca $\theta$ por seu inverso e deve ser tratada de forma consistente.

## Dedução

Condicione em $\Lambda$. E[N]=E[E[N|\Lambda]]=E[\Lambda]=\alpha\theta$. A lei da variância total dá Var(N)=E[Var(N|\Lambda)]+Var(E[N|\Lambda])=E[\Lambda]+\operatorname{Var}(\Lambda)=\alpha\theta+\alpha\theta^2$. Para S, condicione tanto em N quanto na severidade: E[S]=E[N]\mu=\alpha\theta\mu$, e Var(S)=E[N]\sigma^2+\operatorname{Var}(N)\mu^2=\alpha\theta\sigma^2+\alpha\theta(1+\theta)\mu^2$. Para a probabilidade de zero, $\Pr(N=0\mid\Lambda)=e^{-\Lambda}$, então integrar contra a densidade gama dá $\int_0^\infty e^{-\lambda}\lambda^{\alpha-1}e^{-\lambda/\theta}/(\Gamma(\alpha)\theta^\alpha)\,d\lambda=(1+\theta)^{-\alpha}$ ao reconhecer a constante de normalização de uma densidade Gamma($\alpha$, escala $\theta/(1+\theta)$).

## Exemplo resolvido

Tome forma gama $\alpha=5$, escala $\theta=0,4$, média da severidade $\mu=1.000$ e variância da severidade $\sigma^2=250.000$. A média da frequência é $\alpha\theta=5(0,4)=2$ e a variância da frequência é $\alpha\theta(1+\theta)=2(1,4)=2,8$. A média agregada é $2(1.000)=2.000$. A variância agregada é $\alpha\theta\sigma^2+\alpha\theta(1+\theta)\mu^2=2(250.000)+2,8(1.000.000)=500.000+2.800.000=3.300.000$. Para a probabilidade de zero sinistros com $\alpha=3$ e $\theta=0,5$, $(1+0,5)^{-3}=1,5^{-3}=0,296296$, comparada com o valor de Poisson $e^{-1,5}=0,223130$ na mesma média 1,5.

## Contraexemplo

Se a distribuição de mistura não for gama, as fórmulas da binomial negativa para média, variância e probabilidade de zero não valem. Por exemplo, se $\Lambda$ for lognormal com a mesma média e variância de uma gama, a contagem marginal não é binomial negativa e sua probabilidade de zero não é $(1+\theta)^{-\alpha}$. Outra falha é usar as parametrizações por taxa e por escala de forma intercambiável. Se uma gama tem taxa $\beta=1/\theta$, então a variância é $\alpha/\beta^2$, e a fórmula da variância se torna $\alpha\theta(1+\theta)$ apenas quando $\theta$ é a escala; substituir taxa por escala dá a sobredispersão errada. Por fim, as fórmulas exigem variância de mistura gama finita; usar uma distribuição de mistura de cauda pesada pode tornar a variância da contagem infinita.

## Erro comum

Um erro comum é aplicar a variância da Poisson composta $\lambda\mathrm{E}[X^2]$ à frequência binomial negativa. Isso omite o termo de excesso de variância da frequência $\operatorname{Var}(N)-\mathrm{E}[N]=\alpha\theta^2$, que contribui com $\alpha\theta^2\mu^2$ para a variância agregada. Outro erro é tratar a binomial negativa como uma soma de variáveis de Poisson independentes com taxa fixa; a variância extra vem precisamente da taxa aleatória. Os estudantes também confundem a probabilidade de zero $(1+\theta)^{-\alpha}$ com a de Poisson $e^{-\alpha\theta}$ ou usam $e^{-\alpha\theta}$ para a binomial negativa.

## Conceitos relacionados

Esta aula se baseia em Aditividade e afinamento da Poisson composta. Ela fornece a base para a classe Ab0 e a recursão de Panjer para sinistros agregados.
