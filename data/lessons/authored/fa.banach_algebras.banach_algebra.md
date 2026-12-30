# Álgebras de Banach

Uma álgebra de Banach é uma álgebra normada completa cuja norma é submultiplicativa. Essa única desigualdade torna a multiplicação contínua, faz as potências crescerem no máximo geometricamente e disponibiliza a série de Neumann, além de ligar a álgebra à análise.

## Normas de álgebra e submultiplicatividade

Seja $\mathbb{A}$ uma álgebra associativa sobre $\mathbb{F}=\mathbb{R}$ ou $\mathbb{C}$ com uma norma $\|\cdot\|$ que é completa e satisfaz $\|ab\|\le\|a\|\|b\|$ para todos $a,b\in\mathbb{A}$. Então a multiplicação é conjuntamente contínua porque $\|ab-a_0b_0\|\le\|a-a_0\|\|b\|+\|a_0\|\|b-b_0\|$. Uma álgebra de Banach **com unidade** possui um elemento neutro multiplicativo 1; pode-se reescalar a norma de modo que $\|1\|=1$ sem alterar a topologia. Exemplos padrão incluem $\mathbb{C}$ com o valor absoluto, $M_n(\mathbb{C})$ com a norma de operador, $C(X)$ com a norma do supremo para $X$ compacto de Hausdorff e $\ell^1(\mathbb{Z})$ com a convolução. A submultiplicatividade faz parte da definição: nem toda norma de álgebra a satisfaz. Para dois elementos com $\|A\|=6$ e $\|B\|=7$ a desigualdade fornece $\|AB\|\le 6\cdot7=42$. A completude é usada mais adiante para séries e para a teoria espectral.

## A série de Neumann e cotas para o inverso

Seja $\mathbb{A}$ uma álgebra de Banach com unidade e $\|1\|=1$, e seja $x\in\mathbb{A}$ tal que $\|x\|<1$.

## Teorema

Então $1-x$ é invertível e $(1-x)^{-1}=\sum_{n=0}^{\infty}x^n$, com a cota $\|(1-x)^{-1}\|\le1/(1-\|x\|)$.

### Esboço da demonstração

**Esboço da demonstração:** as somas parciais $S_N=\sum_{n=0}^N x^n$ formam uma sequência de Cauchy porque $\|x^{n+1}\|\le\|x\|^{n+1}$ e $\|x\|<1$. A completude produz $S=\lim S_N$. A identidade $(1-x)S_N=1-x^{N+1}$ passa ao limite, pois $\|x^{N+1}\|\to0$, dando $(1-x)S=1$; o mesmo cálculo do outro lado fornece $S(1-x)=1$. A estimativa de norma segue da desigualdade triangular e da série geométrica: $\|S\|\le\sum_{n=0}^{\infty}\|x\|^n=1/(1-\|x\|)$.

## Exemplo resolvido

Se $\|x\|=a/b=56/60$ então a cota é $b/(b-a)=60/4=15$. A desigualdade estrita $\|x\|<1$ e a completude são ambas essenciais.

## Exemplos de dimensão finita: álgebras de matrizes triangulares superiores

O conjunto das matrizes $n\times n$ triangulares superiores sobre $\mathbb{R}$ ou $\mathbb{C}$ é fechado sob multiplicação e adição, logo é uma álgebra de Banach de dimensão finita sob qualquer norma de operador. Sua dimensão é o número de entradas com $i\le j$, ou seja, $1+2+\cdots+n=n(n+1)/2$. **Demonstração do fechamento:** se $A$ e $B$ são triangulares superiores e $i>j$, então $(AB)_{ij}=\sum_{k=1}^n A_{ik}B_{kj}$; cada termo exige $i\le k\le j$, o que é impossível quando $i>j$. Uma soma direta de $k$ cópias dessa álgebra tem dimensão $k n(n+1)/2$. Para $n=18$ e $k=10$ isso dá $10\cdot18\cdot19/2=1710$. A mesma contagem se aplica às matrizes triangulares inferiores e às matrizes estritamente triangulares com multiplicação nilpotente.

## Contraexemplo

Em $M_2(\mathbb{R})$ tome a norma do máximo entrada a entrada $\|A\|_{\max}=\max_{i,j}|a_{ij}|$ e seja $A=B=\begin{pmatrix}1&1\\1&1\end{pmatrix}$. Então $\|A\|_{\max}=\|B\|_{\max}=1$, mas $A^2=\begin{pmatrix}2&2\\2&2\end{pmatrix}$ tem norma $2>1\cdot1$. Portanto, essa norma de álgebra não é submultiplicativa e $M_2(\mathbb{R})$ com a norma do máximo entrada a entrada não é uma álgebra de Banach no sentido aqui utilizado.

### Erro comum

Supor que toda norma de álgebra completa é automaticamente submultiplicativa, ou esquecer a completude ao expandir um inverso como série de Neumann. Só se pode substituir uma norma de álgebra por $c\|\cdot\|$ se a submultiplicatividade sobreviver à constante, de modo que a normalização exige cuidado.

## Conceitos relacionados

Esta aula se apoia em espaços de Banach e na definição de anel. Ela prepara Grupo invertível de uma álgebra de Banach, Espectro de um elemento e Cálculo funcional holomorfo.
