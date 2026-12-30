# Dinâmica de manchas de metapopulação de Levins

Em uma paisagem fragmentada, uma espécie ocupa algumas manchas e deixa outras vazias. O modelo de Levins trata a fração de manchas ocupadas como uma única variável de estado: manchas vazias são colonizadas a uma taxa proporcional à ocupação e ao espaço vazio, enquanto manchas ocupadas se extinguem a uma taxa constante por mancha. O modelo prevê uma ocupação de equilíbrio positiva quando a colonização supera a extinção e extinção regional caso contrário.

## Hipóteses do modelo

Seja $p(t)\in[0,1]$ a fração de manchas de habitat ocupadas no tempo $t$. Seja $c>0$ o parâmetro de taxa de colonização e $e>0$ a taxa de extinção por mancha ocupada. A equação de Levins é $\frac{dp}{dt}=cp(1-p)-ep$. As manchas são idênticas e bem misturadas pela dispersão, as extinções são independentes e não há efeito de resgate nem área explícita de mancha. O espaço de estados é o intervalo fechado $[0,1]$.

## Dedução

### Equação de metapopulação de Levins

A equação $\frac{dp}{dt}=cp(1-p)-ep$ equilibra a colonização $cp(1-p)$ contra a extinção $ep$. A colonização exige tanto uma mancha-fonte ocupada (fator $p$) quanto uma mancha-alvo vazia (fator $1-p$). A extinção é proporcional às manchas ocupadas (fator $p$). Reescrever $\frac{dp}{dt}=p[c(1-p)-e]$ mostra que $p=0$ é sempre um equilíbrio e, para $c>e$, há um segundo equilíbrio $p^*=1-e/c$. A taxa de renovação por mancha na fração ocupada é $e$, enquanto a taxa máxima de colonização por unidade de mancha ocupada ocorre para $p$ pequeno. Em $p=0$ a derivada é $c-e$, então o estado vazio é instável exatamente quando $c>e$.

## Ocupação de manchas no equilíbrio

Para $c>e$ o equilíbrio não nulo é $p^*=1-\frac{e}{c}=\frac{c-e}{c}$. A fração vazia no equilíbrio é $1-p^*=\frac{e}{c}$. A estabilidade decorre de $f'(p)=c(1-2p)-e$ avaliada em $p^*$: $f'(p^*)=c(1-2+2e/c)-e=-c+2e-e=-(c-e)<0$, então $p^*$ é localmente estável. Em $p=0$ a derivada é $c-e>0$, então o habitat vazio é instável. Se $c\le e$, o único equilíbrio biologicamente válido em $[0,1]$ é $p=0$ e ele é globalmente atrator em $[0,1]$ porque $dp/dt=p[c(1-p)-e]\le p(c-e)\le 0$. Aumentar a taxa de colonização eleva a ocupação em direção a um; aumentar a extinção a reduz.

## Limiar de persistência e renovação

O limiar $c=e$ é uma bifurcação transcrítica em que o equilíbrio não nulo colide com o zero e desaparece no estado de extinção. No equilíbrio, o número de colonizações por unidade de tempo é igual ao número de extinções: $cp^*(1-p^*)=ep^*$. Cada mancha ocupada tem tempo de vida médio $1/e$ e cada mancha vazia é colonizada à taxa $cp^*$. A taxa líquida de variação em uma ocupação arbitrária $p$ é $dp/dt=(c-e)p-cp^2$, uma forma logística com ocupação de suporte $1-e/c$ e taxa efetiva de crescimento a baixa densidade $c-e$. Uma interpretação útil para a conservação é que a metapopulação persiste como uma renovação dinâmica, ainda que cada mancha individual possa eventualmente se extinguir.

## Exemplo resolvido

Tome $c=0.6$ por ano e $e=0.2$ por ano. Então $p^*=1-0.2/0.6=2/3\approx 0.6667$, de modo que cerca de 66,67 por cento das manchas estão ocupadas e 33,33 por cento estão vazias. Em $p=0.4$ a taxa é $dp/dt=0.6\cdot 0.4\cdot 0.6-0.2\cdot 0.4=0.144-0.08=0.064$ por ano, então a ocupação aumenta em direção a $2/3$. Se o manejo do habitat reduz $c$ para 0,15 enquanto $e=0.2$, então $c<e$ e a ocupação decresce até zero porque $dp/dt\le 0$ para todo $p\in[0,1]$.

## Contraexemplo e limitações

O modelo de Levins supõe um número infinito de manchas idênticas, então não consegue descrever a extinção quando existem apenas algumas manchas; nesse caso é necessário um modelo estocástico de manchas finitas. Ele também ignora o efeito de resgate, a correlação espacial e a heterogeneidade da área das manchas. Definir $p^*=1-e/c$ com $c<e$ fornece uma fração negativa, que não é um equilíbrio biológico. Por fim, o modelo ignora o efeito Allee na colonização: em ocupação muito baixa, um limiar abaixo do qual a colonização falha pode produzir um limiar de extinção mesmo quando $c>e$ no modelo linear.

### Erro comum

Os estudantes frequentemente interpretam $p^*$ como a probabilidade de que uma mancha específica esteja ocupada para sempre, em vez de uma fração instantânea em um equilíbrio de renovação. No modelo determinístico, a identidade de uma mancha particular não é rastreada; apenas a fração do conjunto é. Outro erro é chamar $c$ de número de manchas colonizadas por ano; $c$ tem unidades por tempo e é multiplicado por $p(1-p)$. Por fim, podem pensar que $c=e$ dá $p=1/2$, mas isso decorre apenas de uma forma particular; aqui $c=e$ dá $p^*=0$.

## Conceitos relacionados

Esta aula se baseia em dinâmicas quadráticas do tipo logístico. Ela leva à destruição de habitat, à dívida de extinção e a extensões espaciais de metapopulação.
