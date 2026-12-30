# Teorema de Stone

O teorema de Stone estabelece uma bijeção entre grupos unitários de um parâmetro fortemente contínuos e operadores autoadjuntos. O gerador autoadjunto é o movimento infinitesimal do grupo, e o teorema espectral converte o grupo em exponenciais do gerador.

## Grupos unitários de um parâmetro e seus geradores

Um **grupo unitário de um parâmetro fortemente contínuo** em um espaço de Hilbert $H$ é uma família $U(t)$, $t\in\mathbb{R}$, de operadores unitários tais que $U(s+t)=U(s)U(t)$ para todos $s,t\in\mathbb{R}$, $U(0)=I$ e $t\mapsto U(t)x$ é contínua para todo $x\in H$.

## Teorema

O teorema de Stone afirma que existe uma bijeção entre tais grupos e operadores autoadjuntos $A$ em $H$, dada por $U(t)=e^{itA}$. O gerador é definido por $Ax=\frac{1}{i}\lim_{t\to0}\frac{U(t)x-x}{t}$ no domínio dos vetores para os quais o limite existe em norma. O domínio $\operatorname{dom}A$ é denso e $A$ é autoadjunto.

### Esboço da demonstração

**Esboço da demonstração:** para um $A$ autoadjunto, o teorema espectral e o cálculo funcional definem $U(t)=\int e^{it\lambda}\,dE(\lambda)$, que é unitário e fortemente contínuo com gerador $A$. Reciprocamente, um grupo unitário fortemente contínuo tem um gerador fechado e antissimétrico $B$ obtido por diferenciação em $t=0$; a teoria espectral de grupos unitários e a resolvente de $B$ produzem um operador autoadjunto $A=iB$ com $U(t)=e^{itA}$. Equivalentemente, o teorema de Stone decorre do teorema espectral para operadores autoadjuntos via a resolvente e a inversão de Fourier. A convenção $e^{itA}$ torna o gerador autoadjunto em vez de antissimétrico.

## Limites de deslocamento e fases espectrais

Para $x\in\operatorname{dom}A$ a função $t\mapsto U(t)x$ é diferenciável com derivada $iU(t)Ax$, logo $\|U(t)x-x\|\le|t|\|Ax\|$ para todo $t\in\mathbb{R}$.

## Exemplo resolvido

Com $t=7$ e $\|Ax\|=11$ a cota superior garantida é 77. A identidade decorre de $U(t)x-x=\int_0^t iU(s)Ax\,ds$ e do fato de que $U(s)$ é uma isometria. O espectro de $U(t)$ é a imagem do espectro de $A$ sob $\lambda\mapsto e^{it\lambda}$; em particular, se $Ax=\lambda x$ então $U(t)x=e^{it\lambda}x$. Se $A$ e $B$ são geradores autoadjuntos que comutam, então o produto $W(t)=e^{itA}e^{itB}$ é um grupo unitário fortemente contínuo com gerador o fecho de $A+B$ no domínio comum. Em um autovetor comum com $Ax=\lambda x$ e $Bx=\mu x$, o gerador $A+B$ tem autovalor $\lambda+\mu$; com $\lambda=-7$ e $\mu=13$ isso dá 6.

## Normas do gerador e representação espectral

Se o gerador $A$ é limitado, então $\|A\|=\sup_{\lambda\in\sigma(A)}|\lambda|$ e $\|U(t)-I\|\le|t|\|A\|$. Para um gerador diagonal com autovalores $a=-9$, $b=12$ e $c=-5$ a norma é $\max(9,12,5)=12$. Para um gerador ilimitado a norma de operador é infinita, mas $U(t)$ ainda é unitário de norma 1 para todo $t$; o grupo de translação $(U(t)f)(x)=f(x+t)$ em $L^2(\mathbb{R})$ tem gerador $i\,d/dx$ (ou sua convenção autoadjunta, dependendo do sinal) em $H^1(\mathbb{R})$, que é ilimitado. O teorema de Stone, portanto, separa a limitação do gerador da unitariedade do grupo. O grupo é contínuo em norma se, e somente se, $A$ é limitado; a continuidade forte vale para todo $A$ autoadjunto pelo teorema da convergência dominada aplicado à medida espectral.

## Contraexemplo

Seja $U(t)$ o grupo de translação $(U(t)f)(x)=f(x+t)$ em $L^2(\mathbb{R})$. Para cada $f$ fixado tem-se $\|U(t)f-f\|_2\to0$ quando $t\to0$ pela continuidade da translação em $L^2$, logo o grupo é fortemente contínuo. No entanto $\|U(t)-I\|=2$ para todo $t\ne0$: escolha uma exponencial normalizada de alta frequência próxima da frequência em que $e^{it\xi}=-1$, ou use um deslocamento de uma função com suporte em dois intervalos separados. Assim, o grupo não é contínuo em norma, e seu gerador é o operador ilimitado $i\,d/dx$ em vez de um operador limitado. A continuidade forte é a hipótese correta no teorema de Stone.

### Erro comum

Confundir continuidade forte com continuidade em norma, ou escrever o gerador como antissimétrico em vez de autoadjunto. Com a convenção padrão da física $U(t)=e^{itA}$ o gerador $A$ é autoadjunto; se escrevemos $U(t)=e^{tB}$ então $B$ é antissimétrico. Além disso, um grupo unitário fortemente contínuo pode ter gerador ilimitado, como mostra o grupo de translação.

## Conceitos relacionados

Esta aula baseia-se em Teorema espectral para operadores autoadjuntos limitados, Medidas a valores de projeção e Operadores ilimitados. Ela prepara a teoria espectral da dinâmica quântica, a teoria de Hille-Yosida e o teorema de Stone para representações de grupos localmente compactos.
