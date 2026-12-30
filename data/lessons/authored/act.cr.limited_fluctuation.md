# Credibilidade clássica de flutuação limitada

A credibilidade de flutuação limitada é o método atuarial clássico para decidir quanto peso dar à experiência própria de um risco em relação a uma taxa manual coletiva. Ela estabelece um padrão de credibilidade plena para que a perda agregada observada fique dentro de uma tolerância em relação ao seu valor esperado com uma probabilidade escolhida. Quando a experiência é insuficiente para a credibilidade plena, um fator de credibilidade parcial de raiz quadrada combina as estimativas observada e prévia.

## Padrão de exposição para credibilidade plena

Seja $X$ a perda agregada com média $\mu$ e desvio padrão $\sigma$. Com $n$ unidades de exposição independentes, a média observada $\bar X$ tem média $\mu$ e variância $\sigma^2/n$. Exigir $\Pr(|\bar X-\mu|\le k\mu)=p$ traz o quantil da normal padrão $z$, resultando em $z\sigma/\sqrt n\le k\mu$. Resolvendo para $n$, obtém-se o padrão de credibilidade plena $n_F=(z/k)^2(\sigma/\mu)^2=(z/k)^2\mathrm{cv}^2$, onde $\mathrm{cv}=\sigma/\mu$ é o coeficiente de variação e $k$ é a tolerância relativa. Com $\mathrm{cv}=1,0$, $k=0,05$ e $z=1,96$ para 95 por cento de confiança, $n_F=(1,96/0,05)^2(1,0)^2=1536,64$.

## Fator de credibilidade parcial de raiz quadrada

A credibilidade parcial atribui um fator $Z=\sqrt{n/n_F}$ quando a exposição real $n$ é inferior a $n_F$, e $Z=1$ quando $n\ge n_F$. A raiz quadrada reflete que o desvio padrão da média observada diminui apenas como $1/\sqrt n$; tomar $Z$ proporcional a $n/n_F$ subestimaria ou superestimaria amostras pequenas. Com $n=384$, $\mathrm{cv}=0,8$, $k=0,05$ e $z=1,96$, o padrão pleno é $n_F=(39,2)^2(0,64)=983,45$, logo $Z=\sqrt{384/983,45}=\sqrt{0,39046}=0,624870$. O valor está entre zero e um, como exigido para um peso de credibilidade.

## Estimativa de sinistro ponderada pela credibilidade

A estimativa ponderada pela credibilidade combina a média observada do risco e a média prévia coletiva: $\hat\mu=Z\bar X+(1-Z)\mu_0$. Com $Z=0,6$, média observada $\bar X=1.200$ e média prévia $\mu_0=1.000$, a estimativa ponderada é $0,6(1.200)+0,4(1.000)=720+400=1.120$. Quanto maior for $Z$, mais próxima a estimativa fica da experiência própria do risco; à medida que $n$ cresce em relação a $n_F$, $Z$ se aproxima de um e a informação prévia acaba sendo ignorada.

## Definição e notação

A credibilidade de flutuação limitada define o padrão de exposição para credibilidade plena $n_F=(z/k)^2(\sigma/\mu)^2=(z/k)^2\mathrm{cv}^2$, onde $k>0$ é a tolerância relativa, $z$ é o quantil da normal padrão correspondente à probabilidade desejada, e $\mathrm{cv}=\sigma/\mu$ é o coeficiente de variação com $\mu>0$. O fator de credibilidade parcial é $Z=\min(1,\sqrt{n/n_F})$ para exposição $n>0$. A estimativa de credibilidade da média é $Z\bar X+(1-Z)\mu_0$. Todas as fórmulas exigem média e exposição positivas, variância finita e aproximação normal para o enunciado de probabilidade.

## Hipóteses e escopo

- O risco subjacente tem média finita $\mu>0$ e variância finita $\sigma^2$, e as exposições têm médias amostrais aproximadamente normais para o cálculo de probabilidade.
- A tolerância $k$ é expressa como fração da média, não como valor em unidades monetárias, e o quantil de confiança $z$ corresponde à probabilidade pretendida.
- As unidades de exposição são independentes e identicamente distribuídas, e a média prévia coletiva $\mu_0$ é conhecida ou estimada a partir de um conjunto maior.
- A credibilidade parcial usa a regra da raiz quadrada e limita $Z$ a um, de modo que a estimativa do risco nunca recebe mais do que o peso de credibilidade plena.

## Dedução

A média amostral observada $\bar X$ de $n$ unidades de exposição independentes tem média $\mu$ e desvio padrão $\sigma/\sqrt n$. Pelo teorema central do limite, $(\bar X-\mu)/(\sigma/\sqrt n)$ é aproximadamente normal padrão. A condição $\Pr(|\bar X-\mu|\le k\mu)=p$ exige que a semilargura $z\sigma/\sqrt n$ seja no máximo $k\mu$, logo $z\sigma/\sqrt n\le k\mu$. Elevando ao quadrado e rearranjando, obtém-se $n\ge(z/k)^2(\sigma/\mu)^2=n_F$. Para a credibilidade parcial, exigir que a variância do erro da estimativa ponderada pela credibilidade seja proporcional à incerteza remanescente produz $Z=\sqrt{n/n_F}$ quando $n<n_F$; exposição maior aumenta $Z$ sem ultrapassar um. A estimativa ponderada é a combinação convexa $Z\bar X+(1-Z)\mu_0$.

## Exemplo resolvido

A perda agregada tem coeficiente de variação $\mathrm{cv}=1,0$. Para $k=0,05$ e $z=1,96$ (95 por cento de confiança), o padrão de credibilidade plena é $n_F=(1,96/0,05)^2(1,0)^2=39,2^2=1536,64$ exposições. Agora tome um risco com $n=384$ exposições, $\mathrm{cv}=0,8$, $k=0,05$ e $z=1,96$. Então $n_F=(39,2)^2(0,8)^2=1536,64(0,64)=983,45$, e $Z=\sqrt{384/983,45}=0,624870$. Se a média observada é $\bar X=1.200$ e a média prévia é $1.000$, a estimativa de credibilidade é $0,624870(1.200)+0,375130(1.000)=749,84+375,13=1.124,97$. Com $Z=0,6$ arredondado, a estimativa seria $1.120$.

## Contraexemplo

A credibilidade de flutuação limitada baseia-se em uma aproximação normal e pode falhar gravemente para perdas de cauda pesada ou amostras pequenas. Se a severidade é Pareto com variância infinita, $\sigma$ é infinito, então $n_F$ é infinito e nenhuma exposição finita obtém credibilidade plena pela fórmula, ainda que exista uma estimativa de média finita. Outra falha é usar um quantil unilateral para um enunciado de tolerância bilateral sem ajustar $z$; para um intervalo bilateral de 90 por cento, precisa-se de $z_{0,95}=1,645$, não de $z_{0,90}=1,282$. Por fim, tratar o fator de credibilidade como uma probabilidade ou como estimativa de correlação é incorreto: ele é um peso escolhido por um critério de variância e não produz por si só uma média posterior bayesiana.

## Erro comum

Um erro comum é escrever $Z=n/n_F$ em vez de $\sqrt{n/n_F}$; isso exagera a influência de amostras pequenas e contradiz a taxa de raiz quadrada da redução do erro padrão. Outro erro é inserir a tolerância $k$ como um número percentual, como 5, em vez de como fração 0,05, o que infla $n_F$ por um fator de $10.000$. Os estudantes também confundem o quantil bilateral $z=1,96$ para 95 por cento de confiança com o unilateral $z=1,645$, e às vezes aplicam a fórmula com $Z>1$ em vez de limitar à credibilidade plena.

## Conceitos relacionados

Esta aula se apoia em Modelo de risco coletivo e distribuições compostas e em O teorema central do limite por funções características. Ela fornece a base para Credibilidade bayesiana exata e distribuições a priori conjugadas.
