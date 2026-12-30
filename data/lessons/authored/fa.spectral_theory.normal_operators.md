# Operadores normais

Um operador limitado é normal quando comuta com seu adjunto. Os operadores normais são exatamente aqueles que possuem uma base ortonormal de autovetores sobre o corpo dos complexos, sua norma é igual ao seu raio espectral e o teorema espectral lhes confere um cálculo funcional sobre seu espectro complexo.

## Operadores normais e normas de adjuntos

Seja $H$ um espaço de Hilbert complexo e $T\in B(H)$. Então $T$ é **normal** quando $TT^*=T^*T$. Isso é equivalente à identidade $\|Tx\|=\|T^*x\|$ para todo $x\in H$, pois $\|Tx\|^2-\|T^*x\|^2=\langle (T^*T-TT^*)x,x\rangle$ e um operador limitado com forma quadrática nula para todo $x$ é nulo sobre $\mathbb{C}$. Operadores autoadjuntos e unitários são normais. A matriz real de rotação e escala $[[a,b],[-b,a]]$ é normal porque $A^*=[[a,-b],[b,a]]$ comuta com $A$. Se $a=sp$ e $b=sq$ com escala $s=6$ e catetos pitagóricos $p=12$, $q=16$ de hipotenusa 20, então $a=72$, $b=96$ e a norma do operador é $\sqrt{a^2+b^2}=6\cdot20=120$. Para operadores normais de dimensão finita, o teorema espectral fornece uma base ortonormal de autovetores, de modo que o operador é unitariamente diagonalizável sobre $\mathbb{C}$.

## Teorema

Para um operador normal $T$, o raio espectral é igual à norma: $\|T\|=\rho(T)=\sup_{\lambda\in\sigma(T)}|\lambda|$. Consequentemente, $\|T^k\|=\|T\|^k$ para todo inteiro positivo $k$ e $\|p(T)\|=\sup_{\lambda\in\sigma(T)}|p(\lambda)|$ para todo polinômio $p$.

## Raio espectral e potências de operadores normais

### Esboço da demonstração

**Esboço da demonstração:** em uma base ortonormal de autovetores para $T$ de dimensão finita, ou por meio da medida espectral no caso geral, $T$ é um operador de multiplicação por uma função limitada e sua norma é o supremo essencial dessa função, que é igual ao maior módulo espectral. As potências multiplicam os valores, de modo que o supremo de $|\lambda|^k$ é a $k$-ésima potência do supremo.

## Exemplo resolvido

Com $\|T\|=r=5$, escalar $c=3$ e expoente $k=4$, obtemos $\|T\|=5$, $\|T^4\|=625$ e $\|3T^4\|=1875$. É a normalidade que transforma a desigualdade $\|p(T)\|\le\sup|p|$ em igualdade; uma matriz não normal pode ter norma muito maior que seu raio espectral.

## Normas de Frobenius e módulos dos autovalores

Se $T$ é normal em um espaço de Hilbert de dimensão finita, a diagonalização unitária $T=U\Lambda U^*$ preserva a norma de Hilbert-Schmidt (Frobenius), de modo que $\|T\|_{HS}^2=\sum_i|\lambda_i|^2$, em que $\lambda_i$ são os autovalores contados com multiplicidade. Além disso, $\operatorname{tr}(T)=\sum_i\lambda_i$ e as projeções espectrais sobre autovalores distintos são duas a duas ortogonais. Para a matriz normal $[[a,b],[-b,a]]$ com $a=10$ e $b=1$, a norma de Frobenius ao quadrado é $2a^2+2b^2=2(100+1)=202$, que é igual à soma dos quadrados dos módulos dos autovalores $a\pm ib$, ou seja, $(a^2+b^2)+(a^2+b^2)=202$. A imagem numérica de um operador normal é a envoltória convexa de seu espectro. Essas fórmulas falham para matrizes não normais: os autovalores sozinhos não determinam a norma de Frobenius quando os autovetores não são ortogonais.

## Contraexemplo

A matriz $T=[[1,1],[0,1]]$ tem apenas o autovalor 1, de modo que seu raio espectral é 1. No entanto, $\|T\|=1$ e $T^2=[[1,2],[0,1]]$ tem norma $\|T^2\|>1$, enquanto a normalidade forçaria $\|T^2\|=\|T\|^2=1$. De fato, $T$ não é normal: $T^*T=[[1,1],[1,2]]$ e $TT^*=[[2,1],[1,1]]$ são diferentes. Assim, operadores não normais não precisam satisfazer $\|T^k\|=\|T\|^k$ nem $\|T\|=\rho(T)$.

### Erro comum

Supor que normal significa autoadjunto ou que os autovalores de um operador normal são reais. Matrizes unitárias e de rotação são normais com autovalores complexos sobre a circunferência unitária. Além disso, sobre o corpo dos reais, uma matriz normal não precisa ter uma base ortonormal de autovetores reais, como mostra uma rotação real.

## Conceitos relacionados

Esta aula se apoia em Operadores adjuntos e Operadores autoadjuntos. Ela prepara Operadores unitários, Teorema espectral para operadores normais e cálculo funcional para operadores normais.
