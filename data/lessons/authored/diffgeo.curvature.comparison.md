# Teoremas de comparação e Bonnet-Myers

Os teoremas de comparação limitam o comportamento de geodésicas, campos de Jacobi e volumes em termos de cotas de curvatura. O teorema de Bonnet-Myers transforma uma cota inferior positiva para a curvatura de Ricci e a completude em uma cota para o diâmetro e em compacidade.

## Definição

Seja $(M,g)$ uma variedade riemanniana completa e conexa. Uma cota inferior para a curvatura de Ricci tem a forma $\operatorname{Ric}(v,v)\ge(n-1)K$ para todo vetor tangente unitário $v$, com $K>0$ uma constante. Uma cota superior para a curvatura seccional tem a forma $K(P)\le K_0$ para todo 2-plano tangente. O espaço modelo de curvatura seccional constante $K$ é a esfera de raio $1/\sqrt K$ quando $K>0$, o espaço euclidiano quando $K=0$ e o espaço hiperbólico quando $K<0$. Para $K>0$, a cota de Bonnet-Myers para o diâmetro é $\pi/\sqrt K$.

## Teorema e demonstração

**Teorema.** Teorema de Bonnet-Myers: se $(M,g)$ é completa e conexa de dimensão $n\ge2$ e $\operatorname{Ric}(v,v)\ge(n-1)K>0$ para todo vetor unitário $v$, então $M$ é compacta, seu grupo fundamental é finito e
$$\operatorname{diam}(M)\le\frac{\pi}{\sqrt K}.$$
Teorema de comparação de Rauch: se as curvaturas seccionais são pelo menos $K$ ao longo de uma geodésica, então um campo de Jacobi com $J(0)=0$ tem norma no máximo a norma do campo de Jacobi correspondente no espaço modelo de curvatura constante $K$; se as curvaturas seccionais são no máximo $K$, vale a cota reversa. Uma cota superior seccional $K_0>0$ fornece uma cota inferior $\pi/\sqrt{K_0}$ para a primeira distância conjugada ao longo de qualquer geodésica.

**Esboço da demonstração.** Para Bonnet-Myers, suponha que uma geodésica minimizante $\gamma:[0,L]$ tenha comprimento $L>\pi/\sqrt K$. Escolha campos de vetores normais paralelos $E_i$ ao longo de $\gamma$ e variações com suporte no interior usando funções $V_i=\sin(\pi t/L)E_i$. Somando a segunda variação (forma índice) sobre $i=1,\dots,n-1$ obtém-se
$$I(V,V)=\int_0^L\left(\sum_i|V_i'|^2-\sum_i\langle R(V_i,\gamma')\gamma',V_i\rangle\right)dt.$$
Usando a cota inferior para a curvatura de Ricci e as funções seno explícitas, essa expressão torna-se estritamente negativa quando $L>\pi/\sqrt K$, contradizendo a minimalidade de $\gamma$. Logo, toda geodésica minimizante tem comprimento no máximo $\pi/\sqrt K$, o que limita o diâmetro e torna $M$ compacta pelo teorema de Hopf-Rinow. Para a comparação de Rauch, escreva a equação de Jacobi em um referencial paralelo como $J''+R_\gamma J=0$ e compare o operador matricial de curvatura ao longo da geodésica com o operador do modelo de curvatura constante usando a comparação de Sturm; o primeiro zero de uma solução modelo limita o primeiro ponto conjugado e o crescimento da norma em ambos os lados da curvatura modelo.

## Exemplo resolvido

Seja $M$ uma $n$-variedade completa com $\operatorname{Ric}(v,v)\ge(n-1)/9$ para todo vetor unitário. Então $K=1/9$, logo $\sqrt K=1/3$ e
$$\operatorname{diam}(M)\le\frac{\pi}{1/3}=3\pi.$$
A esfera redonda de raio 3 atinge a igualdade com diâmetro $3\pi$. Para uma cota superior seccional $K\le1/4$, a primeira distância conjugada ao longo de qualquer geodésica é pelo menos $\pi/\sqrt{1/4}=2\pi$.

## Contraexemplo

O toro plano é completo com $\operatorname{Ric}=0$ e tem diâmetro arbitrariamente grande após escalar a rede, de modo que uma cota inferior positiva para a curvatura de Ricci não pode ser dispensada e uma cota inferior não positiva não fornece cota finita para o diâmetro. Uma variedade incompleta com curvatura positiva também pode ter diâmetro limitado, mas não satisfaz a hipótese de completude necessária ao argumento de Bonnet-Myers.

## Erros comuns

Bonnet-Myers assume uma cota inferior para a curvatura de Ricci, que é mais fraca que uma cota inferior para a curvatura seccional; uma cota seccional implica a cota de Ricci somando $n-1$ curvaturas planares. A constante é $\pi/\sqrt K$, não $\pi/K$, e a igualdade é atingida apenas pela esfera redonda de raio $1/\sqrt K$.

## Conceitos relacionados

Baseia-se em campos de Jacobi, curvatura de Ricci e compacidade. Conduz ao teorema de Myers, aos teoremas da esfera e à teoria da decomposição de Cheeger-Gromoll.
