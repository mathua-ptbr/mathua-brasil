# Teorema espectral para operadores autoadjuntos limitados

O teorema espectral representa todo operador autoadjunto limitado como integração em relação a uma medida com valores em projeções sobre a reta real. Ele fornece um cálculo funcional contínuo, uma fórmula para normas e formas quadráticas e a resolução espectral por trás da medição em mecânica quântica.

## Teorema espectral e cálculo funcional contínuo

Seja $H$ um espaço de Hilbert complexo e seja $A\in B(H)$ autoadjunto.

## Teorema

Então existe uma única medida com valores em projeções $E$ sobre os subconjuntos de Borel de $\mathbb{R}$, com suporte no espectro compacto $\sigma(A)$, tal que $A=\int_{\mathbb{R}}\lambda\,dE(\lambda)$. Equivalentemente, a aplicação $f\mapsto f(A)$ de $C(\sigma(A))$ em $B(H)$ é um $*$-homomorfismo isométrico que estende o cálculo polinomial, com $\|f(A)\|=\sup_{\lambda\in\sigma(A)}|f(\lambda)|$. O espectro $\sigma(A)$ é um subconjunto compacto não vazio de $\mathbb{R}$.

### Esboço da demonstração

**Esboço da demonstração:** a C*-álgebra comutativa com unidade gerada por $A$ e $I$ é isometricamente isomorfa a $C(\sigma(A))$ pelo teorema de Gelfand-Naimark, pois o gerador autoadjunto tem valores de caráter reais; o isomorfismo envia a função coordenada $\lambda$ em $A$ e é o cálculo funcional.

## Exemplo resolvido

Para um polinômio $p(t)=d t^2+c$ e autovalores $a=-4$ e $b=0$, os valores são $p(a)=3\cdot16=48$ e $p(b)=0$, logo $\|p(A)\|=\max(|48|,|0|)=48$.

## Medida espectral e formas quadráticas

Para um vetor fixo $x\in H$, a fórmula $\mu_x(B)=\langle E(B)x,x\rangle$ define uma medida de Borel positiva de massa total $\|x\|^2$, e o operador é recuperado a partir de sua forma quadrática por $\langle Ax,x\rangle=\int_{\mathbb{R}}\lambda\,d\mu_x(\lambda)$. De modo mais geral, $\langle f(A)x,y\rangle=\int f(\lambda)\,d\langle E(\lambda)x,y\rangle$ para $f$ contínua. Para um operador autoadjunto diagonal com autovalores $a=-7$ e $b=15$ e um vetor $x=(u,v)=(6,5)$, a medida espectral é formada pelos dois átomos em $-7$ e 15 com pesos $u^2=36$ e $v^2=25$, logo $\langle Ax,x\rangle=a u^2+b v^2=-7\cdot36+15\cdot25=-252+375=123$. A norma é $\|A\|=\sup_{\lambda\in\sigma(A)}|\lambda|$. As projeções espectrais satisfazem $E(B)^*=E(B)=E(B)^2$, e $A$ é limitado exatamente quando $\lambda$ é limitado no suporte de $E$.

## Traços, potências e projeções

Para um operador autoadjunto $A$ de dimensão finita com autovalores $\lambda_i$, o teorema espectral diagonaliza $A$ por meio de uma base ortonormal, logo $A^2$ tem autovalores $\lambda_i^2$ e $\operatorname{tr}(A^2)=\sum_i\lambda_i^2$. Com autovalores $a=5$, $b=-12$ e $c=-10$, o traço de $A^2$ é $25+144+100=269$. As projeções espectrais sobre autovalores distintos são ortogonais e somam a identidade, e o posto de uma projeção espectral é a multiplicidade do autovalor correspondente. Para um operador autoadjunto limitado, o espectro pode ter partes contínuas, e o teorema espectral ainda fornece uma resolução da identidade mesmo quando não há autovetores; o cálculo funcional $f(A)$ atua sobre todo o espaço de Hilbert e respeita a medida espectral. O teorema se estende a operadores normais substituindo a reta real pelo plano complexo e a operadores autoadjuntos ilimitados com condições de domínio.

## Contraexemplo

Seja $M$ a multiplicação pela coordenada identidade $x$ em $L^2(\mathbb{R})$; isto é, $(Mf)(x)=x f(x)$ no domínio $\{f\in L^2(\mathbb{R}):xf(x)\in L^2(\mathbb{R})\}$. Então $M$ é autoadjunto e ilimitado, pois $\|Mf_n\|/\|f_n\|\to\infty$ para funções com suporte próximo de $|x|$ grande. Isso refuta a afirmação de que todo operador autoadjunto é limitado e, portanto, tem norma dada pelo supremo sobre um espectro compacto; o teorema espectral limitado se aplica a operadores autoadjuntos limitados, enquanto a versão ilimitada usa uma medida espectral sobre o espectro ilimitado e uma condição de domínio.

### Erro comum

Aplicar a fórmula da norma limitada do teorema espectral a uma expressão simétrica ilimitada sem verificar seu domínio, ou supor que o espectro sempre consiste em autovalores. Um operador autoadjunto limitado pode ter espectro contínuo, e um operador diferencial autoadjunto ilimitado exige um domínio autoadjunto cuidadosamente especificado antes que o teorema espectral possa ser invocado.

## Conceitos relacionados

Esta aula se baseia em Operadores autoadjuntos, cálculo funcional contínuo e teoria de Gelfand-Naimark. Ela prepara Medidas com valores em projeções, Operadores ilimitados e o teorema de Stone.
