# Aproximação de posto finito

Um operador de posto finito tem imagem de dimensão finita e é uma soma finita de operadores de posto um. As desigualdades de posto controlam produtos e somas, as normas e os traços de operadores de posto um têm fórmulas fechadas e, em espaços de Hilbert, os operadores de posto finito aproximam todo operador compacto na norma de operador.

## Operadores de posto finito e desigualdades de posto

Um operador $T:X\to Y$ tem **posto finito** quando $\operatorname{ran}T$ tem dimensão finita, com $\operatorname{rank}T=\dim\operatorname{ran}T$. Em um espaço de Hilbert, um operador de posto um é $T(x)=\langle x,u\rangle v$, e todo operador de posto finito é uma soma finita de tais operadores.

## Teorema

Para $A:Y\to Z$ e $B:X\to Y$ limitados, a desigualdade de posto é $\operatorname{rank}(AB)\le\min(\operatorname{rank}A,\operatorname{rank}B)$.

### Esboço da demonstração

Com efeito, $\operatorname{ran}(AB)\subseteq\operatorname{ran}A$, e $AB$ fatora-se pelo espaço de dimensão finita $\operatorname{ran}B$, de modo que seu posto é no máximo $\dim\operatorname{ran}B$.

## Exemplo resolvido

Com $r=7$ e $s=3$, a cota é $\min(7,3)=3$. Para somas em um espaço de dimensão $n$, $\operatorname{rank}(A+B)\le\min(n,r+s)$, pois $\operatorname{ran}(A+B)\subseteq\operatorname{ran}A+\operatorname{ran}B$ e essa soma tem dimensão no máximo $r+s$. Com $n=5$, $r=4$ e $s=3$, a cota é $\min(5,7)=5$. Ambas as cotas são limitantes superiores universais e podem ser estritas.

## Normas e traços de operadores de posto um

Para $T(x)=\langle x,u\rangle v$ com $u,v\ne0$, a desigualdade de Cauchy-Schwarz dá $\|Tx\|\le\|x\|\|u\|\|v\|$, e a igualdade vale em $x=u/\|u\|$, pois $T(u/\|u\|)=\|u\|v$. Logo, $\|T\|=\|u\|\|v\|$. Se $u=s(p,q)$, em que $(p,q,h)$ é um terno pitagórico, e $v$ tem comprimento $t$, a norma é $sht$. Com $s=9$, catetos $p=-9$ e $q=-12$ do terno $(9,12,15)$ dão $\|u\|=9\cdot15=135$, e com $t=10$ a norma do operador é 1350. O adjunto é $T^*(y)=\langle y,v\rangle u$ e, quando domínio e contradomínio coincidem, o traço é $\operatorname{tr}(T)=\langle v,u\rangle$, pois $T$ tem uma única entrada matricial não nula em uma base ortonormal que começa com $u/\|u\|$ e $v/\|v\|$. O operador de posto um é compacto e pertence a toda classe de Schatten, com norma de operador igual à sua norma de traço.

## Aproximação de posto finito e questões de densidade

Em um espaço de Hilbert, todo operador compacto é o limite na norma de operador de suas truncagens de posto finito por valores singulares. **Esboço da demonstração:** para $T$ compacto com valores singulares $s_n\to0$, a truncagem $T_N=\sum_{n=1}^N s_n\langle\cdot,e_n\rangle f_n$ tem posto no máximo $N$, e $\|T-T_N\|=\sup_{n>N}s_n\to0$. Em um espaço de Banach geral, o enunciado análogo é a propriedade de aproximação, que não é automática: Enflo construiu espaços de Banach sem essa propriedade, de modo que nem todo operador compacto em um espaço de Banach arbitrário é limite na norma de operadores de posto finito. Em dimensão finita, todo operador linear tem posto finito no máximo $\dim X$, e seu posto é o posto matricial usual. Os operadores de posto finito são densos nos operadores compactos na norma de operador em todo espaço de Hilbert, e são fechados sob adjuntos e combinações lineares finitas.

## Contraexemplo

Em $\mathbb{R}^2$, sejam $A(x,y)=(x,0)$ e $B(x,y)=(0,y)$ as projeções ortogonais sobre os eixos coordenados. Ambas têm posto 1, mas $AB(x,y)=A(0,y)=(0,0)$, logo $AB$ tem posto 0. Isso refuta a afirmação de que $\operatorname{rank}(AB)=\min(\operatorname{rank}A,\operatorname{rank}B)$ vale sempre; a desigualdade pode ser estrita quando a imagem de $B$ está contida no núcleo de $A$.

### Erro comum

Tratar as cotas de posto como igualdades, ou supor que todo operador compacto em um espaço de Banach arbitrário é limite na norma de operador de operadores de posto finito. O primeiro confunde um limitante superior com o posto exato; o segundo exige a propriedade de aproximação e vale automaticamente em espaços de Hilbert, mas não em todo espaço de Banach.

## Conceitos relacionados

Esta aula baseia-se em Operadores compactos e no posto da álgebra linear. Ela prepara a teoria de Riesz-Schauder, os operadores de Hilbert-Schmidt e a decomposição em valores singulares de operadores compactos.
