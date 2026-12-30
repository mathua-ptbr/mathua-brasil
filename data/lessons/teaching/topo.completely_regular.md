# Espaços Completamente Regulares

**Completamente regular:** Para cada fechado $A$ e ponto $x$ fora de $A$, existe uma função contínua $f:X\to[0, 1]$ com $f(x)=1$ e $f=0$ em $A$. Com $T_1$ isso é Tychonoff; espaços normais e espaços métricos são completamente regulares.

## Resolvido: o separador métrico

Separe $x$ do fechado $A$ em um espaço métrico com distância $d$:

1. Defina $f(y)=d(y, A)/(d(y, A)+d(y, x))$; o denominador é positivo, pois $x$ permanece fora de $A$.
2. Em $A$ o numerador se anula, logo $f=0$ ali; em $x$ o segundo termo se anula, logo $f(x)=1$.
3. Funções distância são contínuas, então $f$ é contínua com valores em [0, 1].

Assim, espaços métricos são completamente regulares por uma fórmula explícita de razão.

## Resolvido: produtos permanecem Tychonoff

Verifique um produto de espaços Tychonoff:

1. Para separar $x=(x_i)$ do fechado $A$, encontre uma coordenada $i$ e uma vizinhança básica que não intersecta $A$.
2. O espaço fator fornece um separador $g$ em $X_i$ que se anula fora dessa vizinhança.
3. Componha com a projeção $\pi_i$: $f=g$ após $\pi_i$ separa $x$ de $A$ no produto.

Assim, produtos de espaços completamente regulares são completamente regulares; $\mathbb{R}^n$ é Tychonoff.

## Resolvido: subespaços de Hausdorff compacto

Coloque um $X$ Tychonoff dentro de um espaço de Hausdorff compacto:

1. Para cada par $(x, A)$ tome a função separadora em [0, 1].
2. Reúna todas elas em uma única aplicação de $X$ em um cubo $[0, 1]^J$.
3. A aplicação é um mergulho, e seu fecho é Hausdorff compacto.

Assim, espaços Tychonoff são exatamente os subespaços de espaços de Hausdorff compactos: a regularidade completa é a condição de mergulhabilidade.
