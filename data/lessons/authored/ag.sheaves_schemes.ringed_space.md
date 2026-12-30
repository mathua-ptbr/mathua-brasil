# Espaços anelados

Um espaço anelado é um espaço topológico equipado com um feixe de anéis, e um morfismo de espaços anelados combina uma aplicação contínua com um pullback compatível de seções de anéis. Anéis locais nos talos e homomorfismos locais tornam os espaços anelados modelos para a geometria algébrica e analítica. Esquemas são precisamente os espaços anelados localmente isomorfos a espectros de anéis, de modo que anéis locais e morfismos locais são a ponte entre a teoria dos feixes e a álgebra comutativa.

## Definições e hipóteses

Um espaço anelado é um par $(X,\mathcal{O}_X)$ em que $X$ é um espaço topológico e $\mathcal{O}_X$ é um feixe de anéis sobre $X$. Para cada aberto $U\subset X$ o anel $\mathcal{O}_X(U)$ é o anel de seções sobre $U$. Um morfismo de espaços anelados $(f,f^\#):(X,\mathcal{O}_X)\to(Y,\mathcal{O}_Y)$ consiste em uma aplicação contínua $f:X\to Y$ e um morfismo de feixes de anéis
$$f^\#:f^{-1}\mathcal{O}_Y\to\mathcal{O}_X,$$
equivalentemente um morfismo $\mathcal{O}_Y\to f_*\mathcal{O}_X$ sobre $Y$.

**Definição.** O espaço anelado $(X,\mathcal{O}_X)$ é localmente anelado se todo talo $\mathcal{O}_{X,x}$ é um anel local. Um morfismo de espaços localmente anelados é um morfismo de espaços anelados cuja aplicação induzida nos talos $\mathcal{O}_{Y,f(x)}\to\mathcal{O}_{X,x}$ é um homomorfismo local: a pré-imagem do ideal maximal de $\mathcal{O}_{X,x}$ é o ideal maximal de $\mathcal{O}_{Y,f(x)}$.

## Teorema e demonstração

**Teorema.** A categoria dos espaços localmente anelados é completa e o funtor espectro $R\mapsto\operatorname{Spec}R$ com seu feixe estrutural define uma equivalência entre o oposto da categoria dos anéis comutativos e a categoria dos esquemas afins, que é uma subcategoria plena dos espaços localmente anelados. Em particular:
1. Para todo anel comutativo $R$, $\Gamma(\operatorname{Spec}R,\mathcal{O}_{\operatorname{Spec}R})\cong R$.
2. Um morfismo de esquemas afins $\operatorname{Spec}S\to\operatorname{Spec}R$ corresponde bijetivamente a um homomorfismo de anéis $R\to S$.
3. Um espaço anelado é um esquema afim precisamente quando é isomorfo a $\operatorname{Spec}R$ para algum anel comutativo $R$ e todo talo é um anel local com a condição de morfismo local induzida.

**Esboço da demonstração.** Defina $X=\operatorname{Spec}R$ com a topologia cujos fechados são $V(I)=\{\mathfrak{p}\supset I\}$. Para $f\in R$ seja $D(f)=\{\mathfrak{p}:f\notin\mathfrak{p}\}$. As localizações $R_f$ formam uma base de abertos e se colam em um feixe $\mathcal{O}_X$ com talos $\mathcal{O}_{X,\mathfrak{p}}=R_{\mathfrak{p}}$, que são anéis locais. A fórmula das seções globais usa a propriedade de feixe e a igualdade das restrições em $D(f)\cap D(g)=D(fg)$ dada pela localização em $R_{fg}$; a cobertura padrão por $D(f_i)$ com $\sum a_if_i=1$ produz uma colagem e reconstrução de 1, resultando em $\mathcal{O}_X(X)\cong R$. Uma aplicação de anéis $R\to S$ induz $f:\operatorname{Spec}S\to\operatorname{Spec}R$ por contração de primos e aplicações de localização nos talos, que são locais, e reciprocamente as seções globais recuperam a aplicação. Essa derivação explica por que os anéis locais nos talos são essenciais para recuperar os ideais maximais e, portanto, os pontos do espectro.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Seja $X=\{p,q\}$ um espaço discreto de dois pontos e seja $\mathcal{O}_X$ o feixe com $\mathcal{O}_X(\{p\})=A$, $\mathcal{O}_X(\{q\})=B$ e $\mathcal{O}_X(X)=A\times B$ com as projeções como restrições. Cada talo é $\mathcal{O}_{X,p}=A$ e $\mathcal{O}_{X,q}=B$. Se $A=B=k$ são corpos, então todo talo é local e $(X,\mathcal{O}_X)$ é um espaço localmente anelado isomorfo a $\operatorname{Spec}(k\times k)$. Seu anel de seções globais $k\times k$ tem dois ideais maximais correspondentes aos dois pontos.

**Contraexemplo.** Um espaço topológico de um único ponto equipado com o feixe constante de anéis $R=k\times k$ é um espaço anelado, mas não é um espaço localmente anelado, porque seu único talo $k\times k$ tem dois ideais maximais e não é um anel local. Seu anel de seções globais é $k\times k$, cujo espectro tem dois pontos em vez de um, de modo que o espaço não é isomorfo a um esquema afim.

**Erro comum.** Os estudantes frequentemente definem um morfismo de espaços anelados apenas por uma aplicação de anéis nas seções globais e esquecem que ele deve ser acompanhado de uma aplicação contínua e de aplicações de feixes compatíveis. Mesmo para esquemas afins, um homomorfismo de anéis $R\to S$ sempre induz uma aplicação contínua $\operatorname{Spec}S\to\operatorname{Spec}R$ que está ausente se apenas se inspecionam as seções globais. A condição de localidade nos talos também é indispensável para morfismos entre esquemas e garante que os ideais maximais correspondam corretamente.

## Conceitos relacionados

Esta lição se apoia em feixes e talos. Ela prepara espectros de anéis, esquemas, produtos fibrados e feixes coerentes como módulos sobre espaços anelados.
