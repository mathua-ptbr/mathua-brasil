# Teoria de Riesz-Schauder

A teoria de Riesz-Schauder é a alternativa de Fredholm para operadores compactos. A equação $(I-K)x=y$ tem a mesma estrutura de solubilidade em dimensão finita que uma equação matricial, e o espectro não nulo de $K$ consiste em autovalores isolados de multiplicidade finita que se acumulam apenas em zero.

## Alternativa de Fredholm e espectro de operadores compactos

Seja $X$ um espaço de Banach e seja $K:X\to X$ compacto.

## Teorema

Então $T=I-K$ é Fredholm de índice 0: $\dim\ker(I-K)=\dim\operatorname{coker}(I-K)<\infty$. A **alternativa de Fredholm** diz que, para $y\in X$, a equação $(I-K)x=y$ é solúvel se, e somente se, todo $f\in X^*$ com $(I-K)^*f=0$ se anula em $y$; equivalentemente, ou $I-K$ é invertível, ou 1 é autovalor de $K$ com um autoespaço não nulo de dimensão finita. O espectro não nulo de $K$ consiste em autovalores isolados de multiplicidade finita, e o único ponto de acumulação possível é 0.

### Esboço da demonstração

**Esboço da demonstração:** se $T=I-K$ tivesse núcleo ou conúcleo de dimensão infinita, o lema de Riesz forneceria uma sequência limitada em seu núcleo ou em um complemento de sua imagem tal que as diferenças dois a dois ficassem afastadas de zero. Como $K$ é compacto, tal sequência não pode existir após aplicar $I-K$. A afirmação de índice zero segue aplicando o mesmo argumento a $T^*=I-K^*$ e usando a compacidade de $K^*$.

## Lacunas do resolvente e autovalores isolados

Longe de zero, o espectro de um operador compacto é discreto. Para o operador diagonal compacto $K=\operatorname{diag}(1/n)$ em $\ell^2$, o espectro não nulo é $\{1/n:n\ge1\}$. Para $\lambda=1/d$ com inteiro $d\ge3$, os pontos espectrais não nulos mais próximos são $1/(d-1)$ e $1/(d+1)$. O mais próximo é $1/(d+1)$, porque $1/d-1/(d+1)=1/(d(d+1))$ é menor que $1/(d-1)-1/d=1/(d(d-1))$.

## Exemplo resolvido

Portanto, o inverso da distância de $1/d$ ao ponto espectral não nulo mais próximo é $d(d+1)$. Para $d=3$, isso é $3\cdot4=12$. À medida que $d$ aumenta, as lacunas diminuem para zero, ilustrando que zero é o único ponto de acumulação. Em $\lambda=1/d$, o operador $d^{-1}I-K$ tem núcleo gerado por $e_d$ e não é invertível.

## Somas de multiplicidades e contagem de autovalores

Autovalores não nulos de um operador compacto têm multiplicidade finita. No modelo em que $a/n$ é um autovalor repetido $n$ vezes para cada $n\ge1$, a multiplicidade total dos autovalores de módulo pelo menos $1/d$ é obtida de $a/n\ge1/d$, o que é equivalente a $n\le ad$. Fazendo $m=ad$, os índices $1,2,\ldots,m$ contribuem com multiplicidades $1,2,\ldots,m$, cuja soma é $m(m+1)/2$. Com $a=2$ e $d=3$, temos $m=6$ e a multiplicidade total é $6\cdot7/2=21$. Essa contagem reflete o fato geral de compacidade de que apenas finitos autovalores podem ter módulo acima de um dado limiar positivo, pois infinitos autovetores independentes acima desse limiar produziriam uma sequência limitada cuja imagem compacta não tem subsequência convergente.

## Contraexemplo

O operador identidade $K=I$ em um espaço de Hilbert de dimensão infinita tem autovalor 1 com multiplicidade infinita, de modo que viola a conclusão de multiplicidade finita de Riesz-Schauder. A identidade é limitada, mas não compacta. De modo semelhante, o deslocamento unilateral tem espectro igual a todo o disco unitário fechado, em vez de um conjunto discreto que se acumula apenas em zero, e também não é compacto.

### Erro comum

Pensar que um operador compacto pode ter infinitos autovalores não nulos dentro de um disco limitado afastado de zero, ou supor que todo ponto espectral não nulo está no conjunto resolvente. Riesz-Schauder permite infinitos autovalores não nulos apenas quando eles tendem a zero, e em um autovalor o resolvente não existe.

## Conceitos relacionados

Esta aula se baseia em Operadores compactos e perturbações de posto finito. Ela prepara Espectro essencial, operadores de Fredholm e índice de Fredholm.
