# Deriva genética de Wright-Fisher e probabilidade de fixação

Em uma população finita, a amostragem aleatória de gametas faz com que as frequências alélicas flutuem mesmo sem seleção. O modelo de Wright-Fisher idealiza essa deriva sorteando a próxima geração a partir de uma distribuição binomial. A deriva reduz a diversidade genética ao longo do tempo e eventualmente fixa um alelo ou o outro; a probabilidade de que um alelo neutro se fixe é igual à sua frequência atual.

## Hipóteses do modelo

Considere uma população diploide com $N$ indivíduos e dois alelos neutros com $2N$ cópias gênicas. Em cada geração não sobreposta, $2N$ cópias gênicas são sorteadas independentemente com reposição do conjunto alélico atual. Se a frequência alélica atual é $p$, o número de cópias do alelo $A$ na próxima geração é $X\sim\operatorname{Binomial}(2N,p)$ e $p'=X/(2N)$. As hipóteses são ausência de seleção, ausência de mutação, ausência de migração, acasalamento aleatório, tamanho populacional constante e gerações não sobrepostas. A aproximação por difusão substitui as gerações discretas por um limite em tempo contínuo quando $N$ é grande.

## Modelo de amostragem de Wright-Fisher

Dada a frequência atual $p$, a contagem na próxima geração tem média $E[X]=2Np$ e variância $\operatorname{Var}(X)=2Np(1-p)$. Portanto, a frequência alélica $p'=X/(2N)$ tem $E[p']=p$, de modo que a frequência alélica é um martingal e a deriva é não enviesada em expectativa, enquanto $\operatorname{Var}(p')=\frac{p(1-p)}{2N}$. O processo tem fronteiras absorventes $p=0$ e $p=1$, pois uma vez que um alelo é perdido ou fixado, nenhuma variação adicional é gerada sem mutação. Condicionado a $p$, o sorteio da próxima geração é independente das gerações anteriores. Para $2N$ grande, as flutuações típicas de frequência por geração são da ordem de $\sqrt{p(1-p)/(2N)}$, pequenas para populações grandes e grandes para populações pequenas.

## Dedução

### Probabilidade de fixação neutra

Seja $u(p)$ a probabilidade de que um alelo com frequência $p$ eventualmente se fixe em $p=1$. Como $p$ é um martingal e os estados absorventes são 0 e 1, o teorema da parada opcional fornece $p=E[p_\infty]=1\cdot u(p)+0\cdot(1-u(p))=u(p)$. Portanto, a probabilidade de fixação neutra é igual à frequência inicial $p$. Se um alelo está presente em $i$ das $2N$ cópias gênicas, sua probabilidade de fixação é $i/(2N)$. Simetricamente, sua probabilidade de perda eventual é $1-i/(2N)$. Para uma nova mutação neutra presente em uma única cópia, a probabilidade de fixação é $1/(2N)$, minúscula em populações grandes. A seleção altera isso ponderando o sucesso reprodutivo; sob neutralidade, cada cópia tem contribuição esperada igual.

## Decaimento da heterozigosidade e variância da deriva

Seja $H_t$ a probabilidade de que duas cópias gênicas escolhidas aleatoriamente na geração $t$ sejam diferentes, ou a heterozigosidade esperada. Sob amostragem neutra de Wright-Fisher, com probabilidade $1/(2N)$ duas linhagens escolhem a mesma cópia parental e coalescem, de modo que são idênticas por descendência; caso contrário, escolhem pais distintos e mantêm a diversidade. Isso fornece $H_{t+1}=H_t\left(1-\frac{1}{2N}\right)$ e, após $t$ gerações, $H_t=H_0\left(1-\frac{1}{2N}\right)^t$. A heterozigosidade decai aproximadamente de forma exponencial como $H_0e^{-t/(2N)}$ para $N$ grande, com o tamanho populacional efetivo controlando a taxa. A variância da frequência alélica após uma geração é $\operatorname{Var}(p')=\frac{p(1-p)}{2N}$, que é o coeficiente de difusão por geração do processo WF.

## Exemplo resolvido

Tome uma população diploide com $N=50$, de modo que $2N=100$ cópias gênicas. Se um alelo está presente em $i=20$ cópias, sua frequência é $p=0,2$ e sua probabilidade de fixação neutra é $i/(2N)=20/100=0,2$, ou 20 por cento. A variância de uma geração da frequência alélica em $p=0,2$ é $p(1-p)/(2N)=0,2\cdot 0,8/100=0,0016$, que equivale a 16 em unidades de $10^{-4}$. Se a heterozigosidade inicial é $H_0=0,4$, após $t=20$ gerações $H_{20}=0,4(1-1/100)^{20}=0,4(0,99)^{20}\approx 0,4\cdot 0,8179=0,3272$, de modo que restam cerca de 32,72 por cento de heterozigosidade.

## Contraexemplo e limitações

O modelo simples de Wright-Fisher supõe $N$ constante e uma única população panmítica; na realidade, o tamanho populacional flutua e a média harmônica de $N$ determina a taxa efetiva de deriva. Ele ignora seleção, mutação e estrutura populacional, todos os quais modificam as probabilidades de fixação e a heterozigosidade. A amostragem binomial supõe sorteios independentes; em espécies com sucesso reprodutivo desigual, o tamanho populacional efetivo $N_e$ é muito menor que o tamanho censitário, de modo que a deriva é mais forte do que $N$ sugere. A fórmula discreta $H_t=H_0(1-1/(2N))^t$ é exata para o processo WF ideal, mas se torna uma aproximação ruim se $N$ for interpretado como tamanho censitário em vez de tamanho efetivo. Por fim, a probabilidade de fixação neutra $p$ aplica-se apenas a alelos neutros; um alelo benéfico tem probabilidade de fixação maior e um deletério, menor.

### Erro comum

Os estudantes frequentemente dizem que a probabilidade de fixação de uma nova mutação é $1/N$ em vez de $1/(2N)$, esquecendo a diploidia, ou usam a contagem atual $i$ em vez da frequência $i/(2N)$. Outro erro é calcular o decaimento da heterozigosidade com fator $1-1/N$ em vez de $1-1/(2N)$. Por fim, podem pensar que a deriva para quando um alelo se torna raro; no modelo WF a deriva continua e a absorção ocorre em tempo esperado finito, embora o tempo esperado até a fixação a partir de $p$ seja maior para frequências intermediárias.

## Conceitos relacionados

Esta aula se baseia no equilíbrio de Hardy-Weinberg e em cadeias de Markov. Ela conduz ao coalescente de Kingman, aos relógios moleculares e à genômica populacional.
