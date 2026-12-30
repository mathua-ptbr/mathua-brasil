# Teorema de Riemann-Roch

Riemann-Roch é a fórmula de dimensão central para sistemas lineares em uma curva projetiva lisa. Ela relaciona a dimensão do espaço de funções com polos prescritos ao grau do divisor, ao gênero da curva e a um termo de correção proveniente do divisor canônico. Em curvas familiares, como a reta projetiva e as curvas elípticas, ela se calcula explicitamente e prevê a dimensão de espaços de funções polinomiais e elípticas.

## Definições e hipóteses

Seja $C$ uma curva projetiva lisa sobre um corpo algebricamente fechado $k$ de gênero $g$, e seja $D$ um divisor sobre $C$ de grau $d$. Recorde que
$$L(D)=\{f\in k(C)^\times:\operatorname{div}(f)+D\ge0\}\cup\{0\},\qquad l(D)=\dim_k L(D).$$
Seja $K_C$ um divisor canônico de $C$, cujo grau é $2g-2$.

**Definição.** O espaço de Riemann-Roch $L(D)$ consiste nas funções racionais cujos zeros e polos satisfazem a restrição imposta por $D$: todo polo de $f$ deve ser cancelado pelo coeficiente de $D$. O índice de especialidade de $D$ é $i(D)=l(K_C-D)$.

## Teorema e demonstração

**Teorema (Riemann-Roch).** Seja $C$ uma curva projetiva lisa de gênero $g$ sobre um corpo algebricamente fechado e seja $D$ um divisor de grau $d$ sobre $C$. Então
$$l(D)-l(K_C-D)=d-g+1.$$
Em particular:
1. Se $d>2g-2$, então $l(K_C-D)=0$ e $l(D)=d-g+1$.
2. Para gênero zero, $l(D)=d+1$ para todo divisor efetivo $D\ge0$.
3. Para gênero um e $d>0$, $l(D)=d$; o divisor canônico tem grau zero e é linearmente equivalente a zero.
4. Para $D=K_C$, $l(K_C)=g$ e $l(0)=1$, e Riemann-Roch se escreve $g-1=\deg K_C-g+1=2g-2-g+1=g-1$.

**Esboço da demonstração.** A demonstração usa a cohomologia de feixes do fibrado de retas $\mathcal{O}_C(D)$. A sequência exata curta de feixes arranha-céu no suporte de $D$ relaciona $H^0(\mathcal{O}_C(D))$ a $L(D)$ e fornece a fórmula da característica de Euler $\chi(\mathcal{O}_C(D))=\deg D+\chi(\mathcal{O}_C)=\deg D+1-g$. A dualidade de Serre afirma que $H^1(C,\mathcal{O}_C(D))\cong H^0(C,\mathcal{O}_C(K_C-D))^\vee$, logo $h^1(\mathcal{O}(D))=l(K_C-D)$. Substituindo em $\chi=h^0-h^1$, obtém-se $l(D)-l(K_C-D)=d-g+1$. Quando $d>2g-2$, o divisor $K_C-D$ tem grau negativo, portanto não possui seções não nulas, pois uma seção não nula daria um divisor efetivo de grau negativo. Essa dedução separa a característica de Euler, de natureza linear, da correção dada pela dualidade de Serre.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Sobre a reta projetiva $C=\mathbb{P}^1_k$ o gênero é $g=0$ e um divisor canônico tem grau $-2$. Tome um ponto $P=\infty$ e o divisor $D=d[\infty]$ de grau $d\ge0$. Então $K_C-D$ tem grau $-2-d<0$, logo $l(K_C-D)=0$ e Riemann-Roch fornece
$$l(D)=d-0+1=d+1.$$
Para $d=3$, isso diz que $l(3[\infty])=4$, com base $1,t,t^2,t^3$, em que $t$ é a coordenada afim. O sistema linear completo $|3[\infty]|$ é, portanto, $\mathbb{P}^3_k$.

**Contraexemplo.** Para grau pequeno, o termo $l(K_C-D)$ não pode ser descartado. Em uma curva lisa de gênero $g=2$, tome $D=0$, com $d=0$. Então $d-g+1=-1$, enquanto $l(0)=1$ e $l(K_C)=g=2$, de modo que $1-2=-1$ se verifica. Se alguém tentasse impor diretamente $l(D)=d-g+1$, obteria o valor impossível $-1$ para a dimensão de um espaço vetorial. O termo de correção $l(K_C-D)$ é essencial no intervalo $d\le2g-2$.

**Erro comum.** Os estudantes às vezes aplicam $l(D)=d-g+1$ a todos os divisores e a todos os gêneros. A igualdade vale apenas quando $D$ tem grau pelo menos $2g-1$, ou quando já se sabe que $l(K-D)=0$. Para divisores pequenos, as seções canônicas contribuem via dualidade de Serre, e no gênero zero todo divisor de grau negativo tem $l=0$, enquanto a fórmula daria um valor positivo incorreto.

## Conceitos relacionados

Esta aula se apoia em divisores, fibrados de retas e gênero. Ela é a principal ferramenta para construir aplicações ao espaço projetivo, classificar curvas e demonstrar a dualidade de Serre em cohomologia de feixes.
