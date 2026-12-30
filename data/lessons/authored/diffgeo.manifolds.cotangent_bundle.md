# Fibrado cotangente

O fibrado cotangente é dual ao fibrado tangente e carrega uma 1-forma canônica e uma forma simplética. Essas estruturas não exigem escolha de métrica nem de coordenadas.

## Definição

Para uma variedade suave $n$-dimensional $M$, o espaço cotangente é $T_p^*M=\operatorname{Hom}_{\mathbb R}(T_pM,\mathbb R)$ e o fibrado cotangente é
$$T^*M=\{(p,\alpha):p\in M,\ \alpha\in T_p^*M\}$$
com projeção $\pi(p,\alpha)=p$. É um fibrado vetorial suave de posto $n$ e uma variedade de dimensão $2n$. Em coordenadas locais $(x^1,\dots,x^n)$, um covetor é $\alpha=\sum_i p_i\,dx^i$, e nas sobreposições $p'_j=\sum_i p_i\,\partial x^i/\partial y^j$.

## Teorema e demonstração

**Teorema.** O fibrado cotangente é um fibrado vetorial suave de posto $n$. A 1-forma de Liouville
$$\theta=\sum_{i=1}^n p_i\,dx^i$$
é definida de forma invariante por $\theta_{(p,\alpha)}(v)=\alpha(d\pi_{(p,\alpha)}v)$. Sua derivada exterior $\omega=-d\theta=\sum_i dx^i\wedge dp_i$ é fechada e não degenerada, logo é uma forma simplética em $T^*M$.

**Esboço da demonstração.** A lei de transformação para $p_i$ é a dual da lei de transformação tangente porque $\alpha(v)$ é invariante. A identidade de cociclo para as jacobianas transpostas inversas decorre da regra da cadeia. Sob uma mudança de coordenadas, o termo proveniente da transformação de $dx^i$ cancela a transformação de $p_i$, de modo que $\theta$ é global. Em coordenadas cotangentes, $-d\theta=\sum_i dx^i\wedge dp_i$ é uma forma skew constante não degenerada, e $d\omega=0$ decorre de $d^2=0$.

## Exemplo resolvido

Em $T^*\mathbb R^2$ com coordenadas $(x,y,p_x,p_y)$, a forma de Liouville é $\theta=p_x\,dx+p_y\,dy$. No ponto $(0,0,3,-1)$, aplique $\theta$ ao vetor tangente $v=(2,4,5,6)$. Como $d\pi(v)=(2,4)$,
$$\theta(v)=p_x\cdot2+p_y\cdot4=3\cdot2+(-1)\cdot4=2.$$
As componentes de momento 5 e 6 não contribuem porque $\theta$ se anula em vetores verticais.

## Contraexemplo

Os fibrados tangente e cotangente de uma variedade geral não são canonicamente isomorfos. Em coordenadas polares, as componentes tangentes se transformam de forma contravariante, enquanto as componentes de covetor se transformam de forma covariante. Além disso, com $\theta=\sum p_i\,dx^i$ a forma simplética é $\omega=-d\theta$; alguns textos usam $\theta=-\sum p_i\,dx^i$ e $\omega=d\theta$.

## Erros comuns

Um covetor não é um vetor tangente com a mesma lei de transformação de coordenadas. A fibra de $T_p^*M$ tem dimensão $n$, não $2n$; o espaço total tem dimensão $2n$ porque a base contribui com outras $n$ dimensões.

## Conceitos relacionados

Baseia-se em aplicações tangentes e formas diferenciais. Conduz a fibrados tensoriais, à identificação métrica dos espaços tangente e cotangente e à geometria simplética.
