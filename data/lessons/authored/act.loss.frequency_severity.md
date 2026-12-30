# Distribuições de frequência e severidade de sinistros

Os prejuízos de seguros de curto prazo são modelados separando o número de sinistros do valor de cada sinistro. A frequência descreve com que frequência os sinistros ocorrem, geralmente por meio de modelos de Poisson, binomial ou binomial negativa, enquanto a severidade descreve a distribuição dos tamanhos individuais dos sinistros. A independência entre frequência e severidade permite expressar a perda agregada esperada e a variância em termos dos momentos de frequência e severidade.

## Sinistros agregados esperados a partir da frequência e severidade

Para uma carteira de $n$ apólices independentes, seja $N_i$ a contagem de sinistros e $X_{ij}$ a severidade do $j$-ésimo sinistro na apólice $i$, com perda agregada $S=\sum_{i=1}^n\sum_{j=1}^{N_i}X_{ij}$. Se frequência e severidade são independentes, a perda agregada esperada é $\mathrm{E}[S]=n\,\mathrm{E}[N]\mathrm{E}[X]$. Com frequência de Poisson de média $\lambda$ e severidade exponencial de média $\theta$, $\mathrm{E}[S]=n\lambda\theta$. Para $n=100$, $\lambda=2$ e $\theta=1{,}000$, a perda agregada esperada é $100(2)(1{,}000)=200{,}000$. A escala linear no tamanho da carteira e na severidade média faz desta fórmula o primeiro passo na precificação e no orçamento.

## Variância dos sinistros agregados para frequência de Poisson

A variância da perda agregada usa a lei da variância total. Para uma apólice, $\operatorname{Var}(S_i)=\mathrm{E}[N]\operatorname{Var}(X)+\operatorname{Var}(N)(\mathrm{E}[X])^2$. Com frequência de Poisson $\mathrm{E}[N]=\operatorname{Var}(N)=\lambda$, e a severidade exponencial tem média $\theta$ e segundo momento $2\theta^2$, logo $\operatorname{Var}(S_i)=\lambda\theta^2+\lambda\theta^2=2\lambda\theta^2$. Para $n$ apólices independentes, a variância da carteira é $n$ vezes esse valor, resultando em $2n\lambda\theta^2$. Com $n=100$, $\lambda=2$ e $\theta=1{,}000$, a variância é $2(100)(2)(10^6)=400{,}000{,}000$ e o desvio padrão é $20{,}000$.

## Excesso agregado esperado sobre uma franquia

As franquias alteram a severidade antes da agregação. Com uma franquia ordinária por sinistro $d$, a seguradora paga $(X-d)_+$; para severidade exponencial, a propriedade sem memória dá $\mathrm{E}[(X-d)_+]=\theta e^{-d/\theta}$. Assim, o pagamento agregado esperado da seguradora é $n\lambda\theta e^{-d/\theta}$. Com $n=100$, $\lambda=2$, $\theta=1{,}000$ e $d=500$, o pagamento esperado por sinistro é $1{,}000e^{-0.5}=606.53$ e o pagamento agregado esperado é $200(606.53)=121{,}306.13$. A franquia reduz o custo esperado em uma fração maior quando os prejuízos são pequenos e quando o ponto de retenção é grande em relação à severidade média.

## Definição e notação

Para uma carteira de $n$ apólices com contagens de sinistros $N_i$ e severidades individuais de sinistros $X_{ij}$, a perda agregada é $S=\sum_{i=1}^n\sum_{j=1}^{N_i}X_{ij}$. Sob independência de frequência e severidade e distribuições idênticas, $\mathrm{E}[S]=n\,\mathrm{E}[N]\mathrm{E}[X]$ e $\operatorname{Var}(S)=n(\mathrm{E}[N]\operatorname{Var}(X)+\operatorname{Var}(N)(\mathrm{E}[X])^2)$. Para frequência de Poisson com média $\lambda$ e severidade exponencial com média $\theta$, $\mathrm{E}[S]=n\lambda\theta$, $\operatorname{Var}(S)=2n\lambda\theta^2$, e o pagamento agregado esperado com franquia ordinária $d$ é $n\lambda\theta e^{-d/\theta}$. Todas as médias e variâncias exigem momentos finitos.

## Hipóteses e escopo

- As contagens de sinistros e as severidades dos sinistros são independentes, e as apólices da carteira são independentes e identicamente distribuídas, salvo indicação em contrário.
- A frequência de Poisson tem média e variância iguais a $\lambda$; a severidade exponencial tem média $\theta$ e variância $\theta^2$.
- Cada sinistro está sujeito à mesma regra de franquia e os sinistros são agregados sem limite de cobertura, salvo se um for especificado.
- As distribuições de severidade têm segundos momentos finitos; severidades de cauda mais pesada podem tornar a variância infinita mesmo quando a média existe.

## Dedução

Condicione ao número de sinistros: $\mathrm{E}[S_i]=\mathrm{E}[\mathrm{E}[S_i\mid N_i]]=\mathrm{E}[N_i]\mathrm{E}[X]$ por independência. Para a variância, a lei da variância total dá $\operatorname{Var}(S_i)=\mathrm{E}[\operatorname{Var}(S_i\mid N_i)]+\operatorname{Var}(\mathrm{E}[S_i\mid N_i])$. Dado $N_i$, a soma de $N_i$ severidades independentes tem variância $N_i\operatorname{Var}(X)$ e média condicional $N_i\mathrm{E}[X]$, logo $\operatorname{Var}(S_i)=\mathrm{E}[N_i]\operatorname{Var}(X)+\operatorname{Var}(N_i)(\mathrm{E}[X])^2$. Para severidade exponencial, $\mathrm{E}[X^2]=2\theta^2$ e $\operatorname{Var}(X)=\theta^2$. A esperança com franquia decorre de $\mathrm{E}[(X-d)_+]=\int_d^\infty(x-d)\theta^{-1}e^{-x/\theta}\,dx=\theta e^{-d/\theta}$, o que pode ser verificado por derivação ou por integração por partes.

## Exemplo resolvido

Tome $n=100$, frequência de Poisson $\lambda=2$ e severidade exponencial de média $\theta=1{,}000$. A perda agregada esperada é $100(2)(1{,}000)=200{,}000$. A variância para uma apólice é $\lambda\mathrm{E}[X^2]=2(2{,}000{,}000)=4{,}000{,}000$, logo a variância da carteira é $100(4{,}000{,}000)=400{,}000{,}000$ e o desvio padrão é $\sqrt{400{,}000{,}000}=20{,}000$. Com uma franquia ordinária $d=500$, o pagamento esperado por sinistro é $1{,}000e^{-500/1000}=1{,}000(0.606531)=606.53$. O pagamento agregado esperado é $200(606.53)=121{,}306.13$, uma redução de $78{,}693.87$ em relação à expectativa sem franquia.

## Contraexemplo

Se frequência e severidade não são independentes, a fórmula do produto para a média pode falhar. Suponha que grandes tempestades aumentem tanto o número de sinistros quanto o tamanho de cada sinistro. Então $\mathrm{E}[N X]\ne\mathrm{E}[N]\mathrm{E}[X]$, e usar $n\lambda\theta$ subestima a perda esperada porque os sinistros chegam com mais frequência quando as severidades são grandes. Outra falha é usar a variância exponencial $2n\lambda\theta^2$ para uma severidade de cauda pesada; se a severidade é Pareto com índice de cauda $\alpha\le2$, o segundo momento é infinito, logo a variância agregada é infinita mesmo que a média seja finita. A fórmula da variância de Poisson também pressupõe ausência de sobredispersão; uma frequência binomial negativa tem variância superior à sua média e aumenta a variância agregada.

## Erro comum

Um erro comum é escrever $\operatorname{Var}(S)=n\lambda\theta^2$ ignorando a variabilidade da contagem de sinistros. Para Poisson composta, a variância é $n\lambda\mathrm{E}[X^2]=2n\lambda\theta^2$ para severidade exponencial, o dobro da variância com contagem fixa. Outro erro é subtrair a franquia de forma ingênua da severidade esperada, usando $\theta-d$ em vez de $\theta e^{-d/\theta}$, o que pode até se tornar negativo quando $d>\theta$. Por fim, misturar unidades de frequência e severidade, como usar uma taxa anual com uma média por sinistro em um período mensal, produz um erro de fator doze na expectativa.

## Conceitos relacionados

Esta aula se baseia em A distribuição binomial e O processo de Poisson. Ela fornece a base para Modelo de risco individual para carteiras fixas, Modelo de risco coletivo e distribuições compostas e Franquias ordinárias e com franquia dedutível e eliminação de perdas.
