# Transformações de Möbius

**Transformação de Möbius:** A aplicação $w=(az+b)/(cz+d)$ com $ad-bc \ne 0$ é bijetora na esfera $\hat{\mathbb C}$. Essas aplicações formam o grupo $PSL(2,\mathbb C)$: elas preservam as razões cruzadas e levam circunferências e retas em circunferências e retas.

## Resolvido: um sobre z é a aplicação de troca

Verifique $w=1/z$ contra a definição:
1. Leia os coeficientes: $a=0$, $b=1$, $c=1$, $d=0$.
2. Teste o determinante: $ad-bc=0-1=-1 \ne 0$.
3. Acompanhe os polos: $w$ leva 0 em $\infty$ e $\infty$ em 0.

Portanto $1/z$ é de Möbius: inversão mais reflexão, trocando o interior e o exterior da circunferência unitária.

## Resolvido: um sobre z fixa a circunferência unitária

Aplique $w=1/z$ a $|z|=1$:
1. Tome os módulos: $|w|=1/|z|$.
2. Imponha $|z|=1$: então $|w|=1$ também.
3. Conclua que a circunferência unitária é aplicada sobre si mesma, com o interior trocando com o exterior.

Assim, as transformações de Möbius preservam a família de circunferências e retas: esta leva a circunferência unitária nela mesma enquanto troca 0 com $\infty$.

## Resolvido: fixando três pontos com z menos um sobre z mais um

Estude $w=(z-1)/(z+1)$:
1. Substitua $z=1$: $w=0/2=0$.
2. Substitua $z=-1$: o denominador se anula, então $w=\infty$.
3. Deixe $|z|$ crescer: $w$ tende a 1.

Assim, uma transformação de Möbius leva 1 em 0, $-1$ em $\infty$ e $\infty$ em 1; em geral, quaisquer três pontos distintos vão para quaisquer outros três, o que é a 3-transitividade.
