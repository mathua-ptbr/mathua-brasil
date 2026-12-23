# Esfera de Riemann e projeção estereográfica

**Esfera de Riemann:** A compactificação de um ponto $\hat{\mathbb C}=\mathbb C \cup \{\infty\}$ é a esfera $S^2$ por meio da projeção estereográfica a partir do polo norte: $(X,Y,Z)$ é levado em $z=(X+iY)/(1-Z)$, e o próprio polo norte é $\infty$.

## Resolvido: um sobre z troca zero e infinito

Acompanhe $w=1/z$ na esfera:
1. Quando $z$ se aproxima de 0, $|w|=1/|z|$ explode, então $w$ tende ao polo norte $\infty$.
2. Quando $|z|$ cresce sem limite, $|w|$ tende a 0, o polo sul.
3. Leia a troca: 0 e $\infty$ permutam de lugar, uma rotação da esfera.

Assim, $\infty$ é um ponto comum da esfera: o comportamento ali é estudado na carta $w=1/z$, onde ele se torna o comportamento em 0.

## Resolvido: a circunferência unitária se eleva ao equador

Eleve $|z|=1$ pela projeção estereográfica:
1. Os pontos com $|z|=1$ satisfazem $X^2+Y^2=(1-Z)^2$ na esfera.
2. Combinado com $X^2+Y^2+Z^2=1$, isso força $Z=0$.
3. Leia a imagem: o equador $Z=0$, uma circunferência na esfera.

Assim, a projeção estereográfica envia circunferências na esfera em circunferências ou retas no plano: o equador dá uma circunferência, enquanto qualquer circunferência que passa pelo polo norte dá uma reta.

## Resolvido: z ao quadrado tem um polo duplo no infinito

Estude $f(z)=z^2$ em $\infty$ por meio de $w=1/z$:
1. Substitua: $g(w)=f(1/w)=w^{-2}$.
2. Leia a singularidade: um polo de ordem 2 em $w=0$.
3. Conclua que $z^2$ tem um polo duplo em $\infty$ na esfera.

Assim, as funções meromorfas na esfera são exatamente as funções racionais: polos de ordem finita em toda parte, incluindo $\infty$, deixam apenas quocientes de polinômios.
