# Seminormas e gauges

Seminormas são os blocos de construção da análise localmente convexa: são funções homogêneas e subaditivas que podem se anular em um subespaço não trivial. Os gauges transformam conjuntos convexos, balanceados e absorventes em seminormas e transformam seminormas de volta em bolas unitárias.

## Axiomas de seminorma e núcleos

Uma função $p:X\to[0,\infty)$ em um espaço vetorial real ou complexo é uma **seminorma** quando $p(\lambda x)=|\lambda|p(x)$ para todos os escalares $\lambda$ e todos os $x\in X$, e $p(x+y)\le p(x)+p(y)$ para todos os $x,y\in X$. Tomando $\lambda=0$ obtém-se $p(0)=0$, e a desigualdade triangular reversa $|p(x)-p(y)|\le p(x-y)$ decorre da subaditividade. O núcleo $N=\{x:p(x)=0\}$ é um subespaço linear: se $p(x)=p(y)=0$ então $p(x+y)=0$ e $p(\lambda x)=0$. Assim, $p$ induz uma norma no quociente $X/N$ por $\|x+N\|=p(x)$ exatamente quando $N$ é fechado, se a completude topológica for desejada. Uma seminorma é uma norma precisamente quando $N=\{0\}$. A desigualdade triangular deve valer para todos os pares, não apenas para vetores da base.

## Gauges de Minkowski de conjuntos balanceados e absorventes

Reciprocamente, seja $A\subseteq X$ absorvente, balanceado e convexo.

## Teorema

Então $p_A$ é uma seminorma e $A$ é recuperado a partir de seu gauge a menos da fronteira: $\{p_A<1\}\subseteq A\subseteq\{p_A\le 1\}$.

### Esboço da prova

A prova usa três passos com quantificadores. A absorção fornece, para cada $x$, um escalar $t_x>0$ com $x\in t_xA$, logo $p_A(x)<\infty$. O balanceamento fornece $p_A(\lambda x)=|\lambda|p_A(x)$ para todo escalar não nulo. A convexidade fornece: se $x\in sA$ e $y\in tA$ com $s,t>0$, então $x+y\in (s+t)A$, portanto $p_A(x+y)\le s+t$, e tomando ínfimos obtém-se a subaditividade. Sem convexidade, o passo da subaditividade pode falhar; sem balanceamento, a homogeneidade pode falhar.

## Gauges de caixa ponderada e de l1

Duas famílias explícitas tornam os axiomas concretos.

## Exemplo resolvido

Em $\mathbb{R}^2$ tome $p(x,y)=|a x-y|$ com $a=8$ em $(-7,11)$: o valor é $|-56-11|=67$, e seu núcleo é a reta $y=ax$. Para o gauge de caixa ponderada $p(x,y)=\max(|x|/a,|y|/b)$ com $a=5$, $b=5$ no ponto escalonado $(a u,b v)$ com $(u,v)=(-2,-8)$ o valor é $\max(2,8)=8$. Para o gauge $\ell^1$ ponderado $p(x,y)=a|x|+b|y|$ com $a=7$, $b=7$ em $(8,7)$ o valor é $7\cdot 8+7\cdot 7=105$. Em cada caso, a homogeneidade e a desigualdade triangular podem ser verificadas termo a termo.

## Contraexemplo

A função $p(x,y)=|xy|^{1/2}$ em $\mathbb{R}^2$ é não negativa e homogênea de grau um, pois $p(\lambda x,\lambda y)=|\lambda|p(x,y)$. Não é uma seminorma: $p(1,0)=0$ e $p(0,1)=0$, enquanto $p((1,0)+(0,1))=p(1,1)=1>0+0$, logo a subaditividade falha. Isso mostra que a homogeneidade sozinha não produz uma seminorma.

### Erro comum

Supor que uma seminorma deve se anular apenas na origem, ou verificar apenas $p(x+y)=p(x)+p(y)$ nos eixos coordenados. Uma seminorma pode ter um núcleo grande, e a subaditividade deve ser testada em pares arbitrários de vetores.

## Conceitos relacionados

Esta aula se apoia em Espaços localmente convexos e espaços vetoriais normados. Ela prepara Espaços de Fréchet, pares duais e as construções do funcional de Minkowski usadas em teoremas de separação.
