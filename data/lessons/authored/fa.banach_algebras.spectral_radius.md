# Fórmula do raio espectral

O raio espectral é o maior módulo de um ponto do espectro. A fórmula de Gelfand identifica-o como a taxa de crescimento assintótica das potências, um resultado que permite calcular espectros a partir de normas e explica por que termos nilpotentes ou fora da diagonal não afetam o crescimento a longo prazo.

## Definição de raio espectral e fórmula de Gelfand

Seja $\mathbb{A}$ uma álgebra de Banach complexa com unidade e $a\in\mathbb{A}$. O **raio espectral** é $\rho(a)=\sup\{|\lambda|:\lambda\in\sigma(a)\}$.

## Teorema

A fórmula do raio espectral, também chamada de fórmula de Gelfand ou fórmula de Beurling-Gelfand, afirma que $\rho(a)=\lim_{n\to\infty}\|a^n\|^{1/n}=\inf_{n\ge1}\|a^n\|^{1/n}$.

### Esboço da demonstração

**Esboço da demonstração:** a submultiplicatividade dá $\|a^{m+n}\|\le\|a^m\|\|a^n\|$, então o lema de Fekete mostra que o limite de $\|a^n\|^{1/n}$ existe e é igual ao ínfimo. Por outro lado, para $|\lambda|>\rho(a)$ a série do resolvente $(\lambda1-a)^{-1}=\sum_{n\ge0}a^n/\lambda^{n+1}$ converge e seu raio de convergência é exatamente $\rho(a)$ pela fórmula de Cauchy-Hadamard aplicada à função analítica com valores em espaço de Banach, o que força $\limsup\|a^n\|^{1/n}\le\rho(a)$. Juntamente com $\rho(a)\le\|a\|$ e com o fato de o raio espectral de $a^n$ ser $\rho(a)^n$, obtém-se a igualdade. O teorema usa o corpo dos complexos; para álgebras reais, faz-se a complexificação.

## Raio espectral de potências e limites de normas

A fórmula é multiplicativa para potências: $\rho(a^k)=\rho(a)^k$ para todo inteiro positivo $k$. Uma demonstração usa o teorema do mapeamento espectral $\sigma(a^k)=\{\lambda^k:\lambda\in\sigma(a)\}$, que dá $\sup|\lambda|^k=(\sup|\lambda|)^k$. Outra demonstração aplica a fórmula de Gelfand ao longo da subsequência $kn$: $\rho(a)^k=\lim_n(\|(a^k)^n\|^{1/(kn)})^k$.

## Exemplo resolvido

Se um operador satisfaz $\|A^n\|=p$ com $n$ positivo, então $p^{1/n}$ é um candidato diretamente calculável para $\rho(A)$; com $n=5$ e $p=32$ a raiz quinta é 2. Do mesmo modo, se $\rho(A)=9$, então $\rho(A^4)=9^4=6561$. A fórmula é uma afirmação assintótica: a sequência $\|a^n\|^{1/n}$ pode oscilar antes de convergir, de modo que se deve tomar o limite ou o ínfimo, e não apenas o primeiro termo.

## Matrizes triangulares e independência dos termos fora da diagonal

Para uma matriz triangular superior $T=\begin{pmatrix}a&b\\0&d\end{pmatrix}$ o polinômio característico é $(\lambda-a)(\lambda-d)$, logo $\sigma(T)=\{a,d\}$ e $\rho(T)=\max(|a|,|d|)$. A entrada fora da diagonal $b$ não tem efeito sobre o espectro nem sobre o raio espectral. Para $a=-12$, $d=5$ e $b=20$ o raio espectral é $\max(12,5)=12$. Essa independência é um caso particular do fato de que adicionar uma perturbação nilpotente ou triangular que comuta altera a estrutura de Jordan, mas não os autovalores da diagonal. Isso também mostra por que $\|T\|$ pode exceder $\rho(T)$ substancialmente quando $b$ é grande, enquanto os autovalores permanecem fixos. Para operadores normais e para operadores autoadjuntos o raio espectral é igual à norma, mas para matrizes gerais a desigualdade $\rho(T)\le\|T\|$ pode ser estrita.

## Contraexemplo

Seja $N=\begin{pmatrix}0&1\\0&0\end{pmatrix}$ com a norma de operador induzida pela norma euclidiana. Então $\|N\|=1$, enquanto $N^2=0$ e $N^m=0$ para todo $m\ge2$. Portanto $\|N^m\|^{1/m}=0$ para $m\ge2$ e $\rho(N)=0<1=\|N\|$. Isso refuta a afirmação de que o raio espectral é sempre igual à norma do operador, e mostra que entradas fora da diagonal podem tornar a norma grande sem criar autovalores não nulos.

### Erro comum

Confundir o raio espectral com a norma, ou calcular $\lim\|a^n\|^{1/n}$ usando apenas $n=1$. A norma é apenas uma cota superior para o raio espectral, com igualdade para operadores normais. Lembre-se também de que a $k$-ésima potência de um espectro é o conjunto das $k$-ésimas potências, e não o conjunto das $k$-ésimas raízes, ao resolver para o espectro de uma potência.

## Conceitos relacionados

Esta aula se apoia em Espectro de um elemento e Conjunto resolvente e resolvente. Ela prepara Cálculo funcional holomorfo, Álgebras C-estrela e o teorema espectral para operadores normais.
