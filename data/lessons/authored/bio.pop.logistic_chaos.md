# Duplicação de período e caos no mapa logístico discreto

O mapa logístico discreto $x_{t+1}=r x_t(1-x_t)$ é um modelo clássico de regulação dependente da densidade com gerações não sobrepostas. À medida que o parâmetro de crescimento $r$ aumenta, o ponto fixo estável perde estabilidade e uma cascata de duplicações de período produz ciclos de período 2, 4 e 8 antes que apareçam órbitas caóticas. O mesmo mapa mostra por que regras biológicas simples podem gerar dinâmicas complicadas.

## Hipóteses do modelo

Seja $x_t\in[0,1]$ a densidade populacional escalonada pela capacidade de suporte e seja $r\in[0,4]$ o parâmetro de crescimento discreto. O mapa é $x_{t+1}=r x_t(1-x_t)$. Esta é a forma de Verhulst normalizada para capacidade de suporte $x=1$ com $r=1+r_{\text{continuous}}$ em baixa densidade. Não estão incluídas estrutura etária, migração, ruído nem atraso temporal.

## Mapa logístico discreto e duplicação de período

Para $0<r<1$ o único ponto fixo em $[0,1]$ é $x=0$ e ele é estável porque o multiplicador é $r<1$. Para $1<r<3$ o ponto fixo não nulo $x^*=1-1/r$ existe e é estável porque $f'(x^*)=r(1-2x^*)=2-r$ tem módulo menor que um. Em $r=3$ o multiplicador é $-1$ e ocorre uma bifurcação de duplicação de período: $x^*$ torna-se instável e surge um dois-ciclo estável. Outras duplicações de período ocorrem em $r\approx 3{,}449$, 3{,}544 e assim por diante, com intervalos encolhendo por um fator próximo de 4,669 até o ponto de acumulação $r_\infty\approx 3{,}5699$, além do qual existem órbitas caóticas.

## Dedução

### Pontos fixos e dois-ciclos

Os pontos fixos resolvem $x=r x(1-x)$. Fatorando, obtém-se $x[r(1-x)-1]=0$, logo $x=0$ e $x^*=1-1/r$ para $r>1$. Um dois-ciclo consiste em pontos distintos $a$ e $b$ com $b=f(a)$ e $a=f(b)$. Algebricamente, são raízes de $f(f(x))-x=0$ diferentes dos pontos fixos. Dividindo pelo fator do ponto fixo, obtém-se a quadrática $r^2 x^2 - r(r+1)x + (r+1)=0$. Seu discriminante é $(r+1)(r-3)$, então os pontos reais do dois-ciclo existem exatamente quando $r\ge 3$, coincidindo com o limiar de duplicação de período. Em $r=3$ o dois-ciclo nasce no ponto fixo $x^*=2/3$.

## Caos e dependência sensível

Uma órbita caótica é limitada e não periódica e exibe dependência sensível das condições iniciais. Para o mapa logístico o expoente de Lyapunov é $\lambda=\lim_{T\to\infty}\frac{1}{T}\sum_{t=0}^{T-1}\ln|f'(x_t)|=\lim\frac{1}{T}\sum\ln|r(1-2x_t)|$. Um expoente positivo significa que condições iniciais próximas se separam exponencialmente como $|\delta x_T|\approx |\delta x_0|e^{\lambda T}$. Em $r=4$ a substituição $x=\sin^2(\pi\theta)$ conjuga o mapa ao mapa tenda $\theta_{t+1}=2\theta_t\pmod 1$, que é um exemplo padrão de caos determinístico com expoente de Lyapunov positivo $\ln 2$. Como o mapa é não linear, caos não significa aleatoriedade: o futuro é determinado pela condição inicial exata.

## Exemplo resolvido

Tome $r=3{,}2$ e $x_0=0{,}25$. Então $x_1=3{,}2(0{,}25)(0{,}75)=0{,}6$. A próxima iteração é $x_2=3{,}2(0{,}6)(0{,}4)=0{,}768$. Em $r=3{,}2$ o ponto fixo não nulo é $x^*=1-1/3{,}2=0{,}6875$ com multiplicador $2-3{,}2=-1{,}2$, cujo módulo excede um, então o ponto fixo é instável e as órbitas são atraídas para um dois-ciclo. Para comparação, $r=2{,}5$ dá $x^*=0{,}6$ e multiplicador $-0{,}5$, então as órbitas convergem para o ponto fixo.

## Contraexemplo e limitações

O caos neste mapa exige $r$ no regime caótico e aritmética exata; a precisão finita de ponto flutuante produz uma órbita eventualmente periódica para aritmética computacional racional. Caos não é o mesmo que ilimitação: para $0\le r\le 4$ o intervalo $[0,1]$ é invariante para frente porque $x(1-x)\le 1/4$ dá $f(x)\le r/4\le 1$. Para $r>4$ algumas órbitas saem de $[0,1]$ e a interpretação biológica como proporção de densidade falha, a menos que se acrescente um teto ou uma regra de retorno.

### Erro comum

Os estudantes frequentemente dizem que o mapa é caótico em $r=3$ porque surgiu um ciclo; em $r=3$ o dois-ciclo acabou de nascer e o ponto fixo é apenas neutramente estável na bifurcação. Eles também confundem a taxa de crescimento logístico contínua com o parâmetro do mapa $r$, levando a unidades e limiares errados. Por fim, podem pensar que um expoente de Lyapunov positivo é incompatível com uma regra determinística; determinismo e dependência sensível podem coexistir.

## Conceitos relacionados

Esta aula se apoia nos mapas de Ricker e de Beverton-Holt. Ela se conecta à estabilidade por teia de aranha, à teoria das bifurcações e ao caos em modelos ecológicos.
