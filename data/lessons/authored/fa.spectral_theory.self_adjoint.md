# Operadores autoadjuntos

Um operador limitado em um espaço de Hilbert é autoadjunto quando é igual ao seu adjunto, equivalentemente quando sua forma quadrática é real para todo vetor. Operadores autoadjuntos têm espectro real, autoespaços ortogonais e um cálculo funcional rico.

## Autoadjunção e espectro real

Seja $H$ um espaço de Hilbert complexo e $T\in B(H)$. Então $T$ é **autoadjunto** quando $\langle Tx,y\rangle=\langle x,Ty\rangle$ para todos $x,y\in H$, equivalentemente $T=T^*$. Sobre um espaço de Hilbert complexo, a autoadjunção é equivalente a $\langle Tx,x\rangle\in\mathbb{R}$ para todo $x\in H$; isso decorre da polarização, pois as partes imaginárias de $\langle Tx,y\rangle$ e $\langle x,Ty\rangle$ são recuperadas a partir das formas quadráticas. Se $T$ é autoadjunto e $Tx=\lambda x$ com $x\ne0$, então $\lambda\|x\|^2=\langle Tx,x\rangle=\overline{\langle Tx,x\rangle}=\overline{\lambda}\|x\|^2$, logo $\lambda\in\mathbb{R}$. Se $Tx=\lambda x$ e $Ty=\mu y$ com $\lambda\ne\mu$, então $\lambda\langle x,y\rangle=\langle Tx,y\rangle=\langle x,Ty\rangle=\mu\langle x,y\rangle$, forçando $\langle x,y\rangle=0$. Para a matriz simétrica $2\times2$ $A=[[a,b],[b,d]]$ o traço é $a+d$; com $a=4$, $b=1$ e $d=2$ o traço é 6, que é igual à soma dos dois autovalores reais.

## Formas quadráticas e quocientes de Rayleigh

A forma quadrática de $T$ é $q(x)=\langle Tx,x\rangle$. Para $A=[[a,b],[b,d]]$ e $x=(u,v)$ calcula-se $q(x)=a u^2+2b u v+d v^2$. Com $a=-3$, $b=-1$, $d=6$ e $x=(4,-2)$ isso é $-3\cdot16+2(-1)(4)(-2)+6\cdot4=-48+16+24=-8$.

## Teorema

Um operador autoadjunto limitado satisfaz $\|T\|=\sup_{\|x\|=1}|\langle Tx,x\rangle|$.

### Esboço da demonstração

**Esboço da demonstração:** Cauchy-Schwarz dá $|\langle Tx,x\rangle|\le\|T\|\|x\|^2$, logo o supremo é no máximo $\|T\|$. Reciprocamente, use a identidade de polarização para expressar $\langle Tx,y\rangle$ em termos das formas quadráticas em $x+y$ e $x-y$; limitando cada termo pelo supremo vezes $\|x\pm y\|^2$ e escolhendo um vetor unitário $x$ com $Tx=\|T\|x$ recupera-se a desigualdade inversa. O máximo sobre a esfera unitária do quociente de Rayleigh é, portanto, o maior valor espectral em módulo.

## Norma espectral e o teorema espectral

Para um operador autoadjunto limitado $T$ o raio espectral é igual à norma do operador: $\|T\|=\sup_{\lambda\in\sigma(T)}|\lambda|$, e $\sigma(T)\subseteq\mathbb{R}$ é um conjunto compacto não vazio. O teorema espectral afirma que existe uma medida a valores em projeções $E$ sobre os subconjuntos de Borel de $\mathbb{R}$ tal que $T=\int_{\mathbb{R}}\lambda\,dE(\lambda)$, e toda função contínua $f:\sigma(T)\to\mathbb{C}$ tem um cálculo funcional com $\|f(T)\|=\sup_{\lambda\in\sigma(T)}|f(\lambda)|$.

## Exemplo resolvido

Para um operador autoadjunto diagonal com autovalores $a=-5$, $b=12$ e $c=-9$ a norma é $\max(5,12,9)=12$. A demonstração do teorema espectral usa a C*-álgebra comutativa gerada por $T$ e o teorema de Gelfand-Naimark, ou um modelo de operador de multiplicação em um espaço de medida. O resultado é a espinha dorsal da teoria quântica de medição e de todo cálculo espectral para matrizes simétricas.

## Contraexemplo

Em $\mathbb{R}^2$ seja $T$ o quarto de volta $T(x,y)=(-y,x)$. Então $\langle Tx,x\rangle=\langle (-y,x),(x,y)\rangle=-xy+xy=0$ para todo $x$, logo a forma quadrática se anula identicamente. No entanto $T\ne0$ porque $T(1,0)=(0,1)$. Assim, sobre um espaço com produto interno real, $\langle Tx,x\rangle=0$ para todo $x$ não força $T=0$; o operador é antiautoadjunto em vez de autoadjunto. Sobre um espaço de Hilbert complexo é preciso tanto a parte real quanto a imaginária da forma quadrática, ou a identidade polarizada, para recuperar o operador.

### Erro comum

Pensar que uma matriz com autovalores reais é automaticamente autoadjunta, ou que um operador limitado tem automaticamente o teorema espectral. A matriz triangular superior $[[1,1],[0,2]]$ tem autovalores reais 1 e 2, mas não é autoadjunta, e seus autovetores não são ortogonais. A autoadjunção exige $T=T^*$, o que força autoespaços ortogonais e espectro real.

## Conceitos relacionados

Esta aula se baseia em Operadores adjuntos e no teorema espectral para matrizes simétricas finitas. Ela prepara Operadores normais, Teorema espectral para operadores autoadjuntos limitados e Medidas a valores em projeções.
