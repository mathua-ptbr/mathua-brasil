# Multiplicidade de interseção

A multiplicidade de interseção mede quão fortemente duas curvas ou subvariedades se encontram em um ponto. Ela é definida algebricamente como o comprimento do anel quociente local pelas duas equações definidoras, o que automaticamente conta a tangência com peso maior do que um cruzamento transversal. As multiplicidades são aditivas e finitas em interseções isoladas, e o teorema de Bézout calcula sua soma global a partir dos graus.

## Definições e hipóteses

Seja $X$ uma superfície lisa sobre um corpo algebricamente fechado $k$ e sejam $C,D\subset X$ duas curvas que se encontram em um ponto $P$ com equações definidoras locais $f,g$ no anel local regular $R=\mathcal{O}_{X,P}$. A multiplicidade de interseção de $C$ e $D$ em $P$ é
$$I_P(C,D)=\dim_k R/(f,g).$$
Para curvas planas $X=\mathbb{A}^2_k$ isto é $\dim_k k[[x,y]]/(f,g)$ porque a completação preserva o comprimento do quociente.

**Definição.** Para uma curva plana $C=V(f)$ em um ponto $P$, a multiplicidade de $C$ em $P$ é o menor grau total de um termo não nulo na expansão de Taylor de $f$ em torno de $P$. Um ramo é liso em $P$ quando essa multiplicidade é um. A multiplicidade de interseção é positiva precisamente quando $P\in C\cap D$ e é infinita se $C$ e $D$ compartilham uma componente local comum.

## Teorema e demonstração

**Teorema.** Sejam $C,D$ curvas planas sobre um corpo algebricamente fechado sem componente comum. Então, para todo $P\in C\cap D$, o quociente $k[[x,y]]/(f,g)$ tem dimensão finita, a multiplicidade de interseção $I_P(C,D)$ é um inteiro positivo, e:
1. $I_P(C,D)=1$ quando $C$ e $D$ se encontram transversalmente com retas tangentes distintas.
2. $I_P(C,D)\ge m_P(C)\,m_P(D)$, com igualdade para cones tangentes genéricos.
3. A multiplicidade de interseção é aditiva: $I_P(C,D_1\cup D_2)=I_P(C,D_1)+I_P(C,D_2)$.
4. Somando sobre todos os pontos de interseção projetivos recupera-se $\deg C\deg D$ pelo teorema de Bézout.

**Esboço da demonstração.** Localizar em $P$ e completar dá um anel de séries de potências $R=k[[x,y]]$, que é regular de dimensão dois. Se $f$ e $g$ não têm fator comum, então $(f,g)$ é $\mathfrak{m}$-primário, de modo que $R/(f,g)$ tem comprimento finito igual à sua dimensão sobre $k$. Quando as retas tangentes são distintas, uma mudança linear de coordenadas as coloca em $f=x+$ termos de ordem superior e $g=y+$ termos de ordem superior, e então $R/(f,g)\cong k$ de dimensão um. Para a aditividade, sejam $D_1=V(g_1),D_2=V(g_2)$; o quociente $R/(f,g_1g_2)$ encaixa-se em uma sequência exata com núcleos $R/(f,g_1)$ e $R/(f,g_2)$, e as dimensões se somam em sequências exatas de módulos de comprimento finito. O enunciado global é o teorema de Bézout. Essa derivação mostra por que contar comprimentos algebricamente codifica automaticamente a tangência.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Em $\mathbb{A}^2_k$, sejam $C=V(y-x^2)$ a parábola e $D=V(y)$ o eixo $x$. Seus pontos de interseção satisfazem $y=0$ e $0=x^2$, então o único ponto é $P=(0,0)$. Localmente,
$$k[[x,y]]/(y-x^2,y)\cong k[[x]]/(x^2),$$
que tem base $1,x$ e dimensão 2. Assim, $I_P(C,D)=2$: o eixo $x$ é tangente à parábola na origem e a encontra com multiplicidade dois. Em contrapartida, a reta vertical $V(x)$ encontra $C$ em $P$ com
$$k[[x,y]]/(y-x^2,x)\cong k[[y]]/(y)\cong k,$$
de modo que $I_P(C,V(x))=1$ porque a reta é transversal à parábola na origem.

**Contraexemplo.** Se duas curvas compartilham uma componente comum, a multiplicidade de interseção não é finita. Para $C=V(y)$ e $D=V(y(y-1))$ no plano afim, a equação local $g=y(y-1)$ compartilha o fator $y$ com $f=y$, então em todo ponto do eixo $x$ o quociente $R/(y,y(y-1))$ não é zero-dimensional e $I_P$ não está definida como comprimento finito. A hipótese do teorema de Bézout que exclui componentes comuns é, portanto, necessária.

**Erro comum.** Um estudante pode contar apenas os pontos de interseção distintos e ignorar a multiplicidade. A parábola tangente e o eixo $x$ acima têm um único ponto de interseção distinto, mas multiplicidade de interseção dois. Na contagem projetiva de Bézout, uma cúbica e uma reta dão três contados com multiplicidade, não necessariamente três pontos distintos; é preciso incluir os comprimentos locais ou as multiplicidades em cada ponto.

## Conceitos relacionados

Esta aula se apoia em anéis locais, pontos lisos e fatoração de equações polinomiais. Ela fundamenta o teorema de Bézout, a teoria de interseção em superfícies e a definição de invariantes delta de singularidades de curvas planas.
