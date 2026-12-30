# Aditividade e afinamento do modelo de Poisson composto

O modelo de Poisson composto é a ferramenta central dos sinistros agregados de curto prazo: as chegadas de sinistros seguem um processo de Poisson e os valores dos sinistros são i.i.d. e independentes das chegadas. Duas propriedades estruturais o tornam especialmente tratável: a soma de variáveis de Poisson composto independentes permanece Poisson composta, e o afinamento de um processo de Poisson composto por uma classificação aleatória produz componentes de Poisson composto independentes. Essas propriedades sustentam a agregação de riscos, a segmentação e a recursão de Panjer.

## Perda agregada esperada para uma soma de modelos de Poisson composto

Sejam $S_1$ e $S_2$ perdas agregadas de Poisson composto independentes com taxas $\lambda_1,\lambda_2$ e distribuições de severidade $F_1,F_2$. Então $S=S_1+S_2$ é Poisson composta com taxa $\lambda=\lambda_1+\lambda_2$ e distribuição de severidade $F$ igual à mistura $(\lambda_1/\lambda)F_1+(\lambda_2/\lambda)F_2$. A perda agregada esperada é $\mathrm{E}[S]=\lambda_1\mu_1+\lambda_2\mu_2$, em que $\mu_j$ é a severidade média na componente $j$. Com $\lambda_1=2$, $\mu_1=1{,}000$, $\lambda_2=3$ e $\mu_2=1{,}500$, a perda esperada combinada é $2{,}000+4{,}500=6{,}500$.

## Variância de uma soma de modelos de Poisson composto

A variância também se soma entre componentes independentes. Para uma componente de Poisson composto cuja distribuição de severidade tem segundo momento $m_{2,j}=\mathrm{E}[X_j^2]$, sua variância é $\lambda_j m_{2,j}$. Logo, a variância combinada é $\operatorname{Var}(S)=\lambda_1 m_{2,1}+\lambda_2 m_{2,2}$. Para severidades exponenciais com médias $\theta_1,\theta_2$, $m_{2,j}=2\theta_j^2$, de modo que a variância é $2\lambda_1\theta_1^2+2\lambda_2\theta_2^2$. Com $\lambda_1=2$, $\theta_1=1{,}000$, $\lambda_2=3$ e $\theta_2=1{,}500$, a variância é $2(2)(10^6)+2(3)(2.25\times10^6)=4{,}000{,}000+13{,}500{,}000=17{,}500{,}000$.

## Taxa de severidade e média agregada do modelo de Poisson composto afinado

O afinamento classifica cada sinistro de forma independente como tipo A com probabilidade $p$ e tipo B com probabilidade $1-p$. Se o processo original tem taxa $\lambda$ e distribuição de severidade $F$, então os sinistros do tipo A formam um processo de Poisson composto com taxa $\lambda_A=\lambda p$ e a mesma distribuição de severidade para os sinistros do tipo A, e de modo análogo $\lambda_B=\lambda(1-p)$, independentemente entre si. A perda agregada esperada dos sinistros do tipo A é $\lambda_A\mu=\lambda p\mu$. Com $\lambda=10$, $p=0.30$ e $\mu=2{,}000$, a perda esperada do tipo A é $10(0.30)(2{,}000)=6{,}000$.

## Definição e notação

Uma perda agregada de Poisson composto tem $S=\sum_{i=1}^N X_i$, em que $N\sim\text{Poisson}(\lambda)$, os $X_i$ são i.i.d. com distribuição de severidade $F$, e $N$ é independente dos $X_i$. Se $S_1,S_2$ são Poisson compostas independentes com parâmetros $(\lambda_1,F_1)$ e $(\lambda_2,F_2)$, então $S_1+S_2$ é Poisson composta com taxa $\lambda_1+\lambda_2$ e mistura de severidades $(\lambda_1/\lambda)F_1+(\lambda_2/\lambda)F_2$. Sob afinamento independente com probabilidade de classificação $p$, o processo do tipo A tem taxa $\lambda p$ e distribuição de severidade $F_A$ correspondente à severidade condicional dos sinistros do tipo A. Todas as somas e misturas exigem taxas positivas ou interpretação de limite caso a caso.

## Hipóteses e escopo

- As chegadas de sinistros seguem um processo de Poisson com taxa constante $\lambda$, de modo que as contagens em intervalos disjuntos são Poisson independentes e os valores dos sinistros são independentes dos instantes de chegada.
- As severidades são i.i.d. e independentes da contagem de sinistros; têm primeiro e segundo momentos finitos quando se calculam médias e variâncias.
- As classificações do afinamento são independentes entre os sinistros e independentes dos valores dos sinistros e dos instantes de chegada.
- A soma de processos de Poisson composto exige independência entre os processos componentes.

## Dedução

Para a média e a variância, condicione na contagem de Poisson: $\mathrm{E}[S]=\lambda\mu$ e $\operatorname{Var}(S)=\lambda\mathrm{E}[X^2]$, pois $\mathrm{E}[N]=\operatorname{Var}(N)=\lambda$. Para a aditividade das médias, a linearidade da esperança dá diretamente $\mathrm{E}[S_1+S_2]=\lambda_1\mu_1+\lambda_2\mu_2$. Para as somas, o processo de pontos agrupado é de Poisson com taxa $\lambda_1+\lambda_2$; a probabilidade de que o próximo sinistro pertença à componente 1 é $\lambda_1/(\lambda_1+\lambda_2)$, o que fornece a distribuição de severidade da mistura. Para o afinamento, cada chegada é rotulada de forma independente como A com probabilidade $p$; pela propriedade de afinamento dos processos de Poisson, as chegadas do tipo A formam um processo de Poisson com taxa $\lambda p$, e seus valores de sinistro mantêm a distribuição de severidade condicional original.

## Exemplo resolvido

Considere dois modelos de Poisson composto independentes: a componente 1 tem taxa $\lambda_1=2$ e severidade exponencial de média $\theta_1=1{,}000$; a componente 2 tem taxa $\lambda_2=3$ e severidade exponencial de média $\theta_2=1{,}500$. A perda esperada combinada é $2(1{,}000)+3(1{,}500)=2{,}000+4{,}500=6{,}500$. A variância combinada é $2(2)(1{,}000)^2+2(3)(1{,}500)^2=4{,}000{,}000+13{,}500{,}000=17{,}500{,}000$, o que dá desvio padrão de aproximadamente $4{,}183.30$. Para o afinamento com $\lambda=10$, $p=0.30$ e $\mu=2{,}000$, a taxa do tipo A é 3 e sua perda agregada esperada é $3(2{,}000)=6{,}000$. A parte do tipo B tem taxa 7 e perda esperada $14{,}000$.

## Contraexemplo

A aditividade dos modelos de Poisson composto falha quando os processos componentes são dependentes, por exemplo quando a mesma tempestade gera sinistros em duas linhas de negócio. Se $S_1$ e $S_2$ são positivamente correlacionados, a variância de $S_1+S_2$ inclui um termo de covariância positivo $2\operatorname{Cov}(S_1,S_2)$ que a fórmula da soma independente omite. Outra falha é aplicar a fórmula da mistura de severidades sem verificar as taxas: se ambas as taxas são zero, a mistura é indefinida, e se uma componente tem taxa zero, seu peso é zero, de modo que ela nada contribui. Por fim, o afinamento pressupõe classificação independente do valor do sinistro; se os sinistros do tipo A são sistematicamente maiores que os do tipo B, o processo do tipo A não mantém a distribuição de severidade original e sua perda esperada não é $\lambda p\mu$.

## Erro comum

Um erro comum é somar as variâncias sem somar as taxas, ou trocar os pesos das componentes na mistura de severidades. A taxa do processo combinado é $\lambda_1+\lambda_2$, não a média das taxas, e o peso da mistura sobre $F_1$ é $\lambda_1/(\lambda_1+\lambda_2)$. Outro erro é usar a taxa original $\lambda$ para uma componente afinada, superestimando sua perda esperada por um fator de $p$. Na variância de uma soma, os estudantes às vezes incluem o termo do quadrado da média duas vezes ou esquecem que, para Poisson composta, a variância já é igual à taxa vezes o segundo momento, e não à taxa vezes a variância.

## Conceitos relacionados

Esta aula se apoia no modelo de risco coletivo e em distribuições compostas. Ela fornece a base para a mistura Poisson-gama e a binomial negativa composta, para o resseguro de quota-parte e de excesso de sinistros e para o processo de superávit clássico de Cramer-Lundberg.
