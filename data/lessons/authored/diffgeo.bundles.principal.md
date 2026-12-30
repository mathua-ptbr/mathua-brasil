# Fibrados principais $G$

Um fibrado principal é uma variedade com uma ação livre e própria de um grupo de Lie e uma base quociente. Os fibrados de referenciais são os fibrados principais ligados a fibrados vetoriais e à teoria de gauge.

## Definição

Seja $G$ um grupo de Lie e $M$ uma variedade diferenciável. Um fibrado principal $G$ é uma variedade diferenciável $P$ com uma ação à direita diferenciável de $G$ sobre $P$, uma aplicação diferenciável sobrejetora $\pi:P\to M$ e uma trivialização local em torno de cada $p\in M$: um aberto $U\subseteq M$ e um difeomorfismo $G$-equivariante $\pi^{-1}(U)\cong U\times G$, em que $G$ age sobre $U\times G$ por translação à direita no segundo fator. A ação é livre (se $x\cdot g=x$ então $g=e$) e própria (a aplicação $(x,g)\mapsto(x,x\cdot g)$ é própria). Para uma variedade diferenciável $M$ de dimensão $n$, o fibrado de referenciais lineares $\mathrm{GL}(M)$ tem fibra $\mathrm{GL}(n,\mathbb R)$ e o fibrado de referenciais ortonormais de uma métrica riemanniana tem fibra $\mathrm{O}(n)$.

## Teorema e demonstração

**Teorema.** Para um fibrado principal $G$ $\pi:P\to M$, o quociente $P/G$ é homeomorfo e difeomorfo a $M$ e cada fibra é uma órbita livre de $G$, logo difeomorfa a $G$. A dimensão total é $\dim P=\dim M+\dim G$. As trivializações locais têm transições dadas por funções $g_{\alpha\beta}:U_\alpha\cap U_\beta\to G$ que satisfazem a identidade do cociclo. Um fibrado principal é trivial se e somente se admite uma seção diferenciável global. O fibrado de referenciais ortonormais de uma variedade de dimensão $n$ tem grupo $\mathrm{O}(n)$ de dimensão $n(n-1)/2$ e o fibrado de referenciais lineares tem grupo $\mathrm{GL}(n,\mathbb R)$ de dimensão $n^2$.

**Esboço da demonstração.** A trivialidade local identifica cada fibra sobre $U$ com $G$ como $G$-espaço à direita, e o quociente de cada órbita é um único ponto da base porque a ação é livre e transitiva na fibra. A propriedade e a liberdade garantem que o quociente $M=P/G$ é de Hausdorff e uma variedade diferenciável, e $\pi$ é uma submersão diferenciável. As trivializações locais fornecem cartas em $P$ cujas dimensões somam as dimensões da base e do grupo. Nas interseções, compor trivializações produz uma função em $G$ porque ambas são $G$-equivariantes, e a associatividade dá a identidade do cociclo. Uma seção global escolhe um ponto em cada órbita, produzindo uma trivialização $G$-equivariante $M\times G\cong P$; reciprocamente, uma trivialização fornece a seção identidade. As dimensões de $\mathrm{O}(n)$ e $\mathrm{GL}(n,\mathbb R)$ vêm das entradas independentes das matrizes ortogonais e gerais.

## Exemplo resolvido

Para o fibrado de referenciais ortonormais de uma variedade riemanniana de dimensão 2, a fibra $\mathrm{O}(2)$ tem dimensão $2\cdot1/2=1$, logo o fibrado total tem dimensão $2+1=3$. Para o fibrado de referenciais lineares de uma variedade diferenciável de dimensão 3, $\dim\mathrm{GL}(3,\mathbb R)=3^2=9$, e a dimensão total é $3+9=12$. Um fibrado principal não trivial sobre $S^2$ com grupo de estrutura $U(1)$ é a fibração de Hopf $S^3\to S^2$: sua dimensão total é 3, a dimensão da base é 2 e a dimensão da fibra é 1; ele não admite seção global porque $S^3$ não é difeomorfo a $S^2\times S^1$.

## Contraexemplo

Uma ação livre pode não ter quociente diferenciável de Hausdorff se a propriedade falhar. A ação de $\mathbb R$ sobre o toro $T^2$ por translação de inclinação irracional tem órbitas densas, de modo que o fecho de cada órbita é todo o $T^2$ e o espaço de órbitas tem topologia trivial, mas não é de Hausdorff. Ele não é um fibrado principal na categoria das variedades diferenciáveis. Além disso, o fibrado de Hopf $S^3\to S^2$ é um genuíno fibrado principal $U(1)$ que não é globalmente trivial.

## Erros comuns

Um fibrado principal nem sempre é um produto $M\times G$; a fibração de Hopf é o exemplo não trivial padrão. Além disso, o grupo de estrutura age livremente à direita, e as funções de transição tomam valores em $G$ com uma condição de cociclo; elas não são seções arbitrárias de um fibrado vetorial.

## Conceitos relacionados

Baseia-se em fibrados vetoriais e grupos quociente. Conduz a fibrados associados, conexões de Ehresmann, formas de curvatura e classes características.
