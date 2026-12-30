# Pontos suaves e singulares

Pontos suaves são os pontos em que uma variedade se parece localmente com o espaço afim de sua dimensão. Algebricamente, são os pontos em que o anel local é regular e, para uma variedade definida por equações, são detectados pelo posto da matriz jacobiana. O conjunto dos pontos singulares é fechado e próprio para uma variedade reduzida sobre um corpo perfeito, de modo que uma variedade é em geral suave em um subconjunto aberto denso, mesmo quando possui singularidades isoladas.

## Definições e hipóteses

Seja $X$ uma variedade afim de dimensão $d$ sobre um corpo algebricamente fechado $k$. Um ponto fechado $P\in X$ é suave quando o anel local $\mathcal{O}_{X,P}$ é um anel local regular, equivalentemente quando a matriz jacobiana de um conjunto de geradores de $I(X)$ em $P$ tem posto $n-d$, onde $X\subset\mathbb{A}^n_k$.

**Definição.** Um ponto $P\in X$ é singular quando não é suave, o que, para uma hipersuperfície $X=V(f)\subset\mathbb{A}^n_k$, significa que o gradiente $\nabla f(P)$ se anula. O lugar suave é $X_{\mathrm{sm}}=\{P\in X:P\text{ suave}\}$ e o lugar singular é $X_{\mathrm{sing}}=X\setminus X_{\mathrm{sm}}$. Uma variedade é suave se todo ponto é suave, e singular caso contrário.

## Teorema e demonstração

**Teorema.** Seja $X$ uma variedade afim irredutível de dimensão $d$ sobre um corpo algebricamente fechado $k$. Se $X$ é definida pelas equações $f_1,\dots,f_m\in k[x_1,\dots,x_n]$, então
$$X_{\mathrm{sing}}=\{P\in X:\operatorname{rank} J(P)<n-d\}.$$
O lugar singular é um subconjunto fechado de Zariski próprio de $X$, de modo que o lugar suave é não vazio, aberto de Zariski e denso em $X$. Em um ponto suave $P$, a completação $\widehat{\mathcal{O}}_{X,P}$ é isomorfa ao anel de séries de potências formais $k[[t_1,\dots,t_d]]$.

**Esboço da demonstração.** A condição $\operatorname{rank} J(P)<n-d$ é dada pelo anulamento de todos os menores $(n-d)\times(n-d)$ de $J(P)$. Cada menor é um polinômio em $P$, logo o lugar singular é definido pelo ideal gerado pelas equações de $X$ e por esses menores, sendo portanto fechado de Zariski. Para ver que é próprio, escolha um ponto em que um subconjunto maximal independente de equações tenha posto máximo; para uma variedade irredutível sobre um corpo algebricamente fechado, tal ponto existe pelo critério jacobiano e pela planura genérica da aplicação para um espaço afim de dimensão $d$ fornecida pela normalização de Noether. Anéis locais regulares possuem parâmetros regulares $t_1,\dots,t_d$ cujas imagens formam um sistema de parâmetros, e o teorema formal da função inversa fornece o modelo em séries de potências. Essa dedução explica por que as singularidades são subconjuntos fechados excepcionais.

A suavidade é local: pode ser verificada em qualquer cobertura afim aberta e não se altera ao passar a um modelo birracional regular nem por uma mudança linear de coordenadas do espaço ambiente.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** A curva plana $V(y^2-x^3)\subset\mathbb{A}^2_k$ sobre um corpo algebricamente fechado de característica diferente de 2 e de 3 tem polinômio definidor $f=y^2-x^3$ com gradiente $(-3x^2,2y)$. Impor $f=0$ dá $y^2=x^3$; anular ambas as derivadas parciais dá $x=0$ e $y=0$. Assim, o lugar singular é o único ponto $\{(0,0)\}$. Todo outro ponto da curva, como $(1,1)$ e $(1,-1)$, tem gradiente $(-3,\pm2)\neq(0,0)$ e é suave.

**Contraexemplo.** A suavidade pode falhar mesmo para uma curva irredutível: a cúspide $y^2=x^3$ é irredutível e tem um ponto singular isolado na origem. Reciprocamente, uma variedade redutível não é automaticamente singular em todos os pontos: a união de duas retas que se intersectam $V(xy)$ é suave fora do ponto de interseção $(0,0)$ e singular apenas ali, pois a jacobiana tem posto máximo um em cada ramo suave fora da origem.

**Erro comum.** Os estudantes às vezes julgam a suavidade observando os pontos reais ou verificando se o conjunto de zeros reais se parece com uma variedade diferenciável. Sobre $\mathbb{R}$, a cônica $V(x^2+y^2+1)$ não tem pontos reais, mas sua complexificação é uma cônica suave sobre $\mathbb{C}$. A suavidade é uma condição algébrica calculada a partir da jacobiana sobre o corpo de base e seu fecho algébrico, não da topologia dos pontos reais.

## Conceitos relacionados

Esta lição se apoia no espaço tangente de Zariski e nos anéis locais. Ela prepara lugares singulares e ideais jacobianos, normalização de curvas e resolução de singularidades por explosões.
