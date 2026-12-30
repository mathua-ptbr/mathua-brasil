# Classes de Schatten

As classes de Schatten interpolam entre os operadores de classe traço em p=1 e os operadores limitados em p=infinito, com os operadores de Hilbert-Schmidt em p=2. São espaços de sequências não comutativos cujas normas são definidas a partir dos valores singulares.

## Normas p de Schatten e valores singulares

Para $1\le p<\infty$ defina a $p$-classe de Schatten $S_p(H)=\{T\in B(H):\sum_{n=1}^{\infty}s_n(T)^p<\infty\}$ com norma $\|T\|_p=(\sum_{n=1}^{\infty}s_n(T)^p)^{1/p}$. O caso $p=1$ é a classe traço com a norma traço, $p=2$ é a classe de Hilbert-Schmidt, e $p=\infty$ é $B(H)$ com a norma de operador $\|T\|_\infty=\sup_n s_n(T)$. Cada $S_p$ é um ideal bilateral em $B(H)$ para $1\le p<\infty$, e $S_p\subseteq S_q$ sempre que $1\le p\le q\le\infty$. Para um operador diagonal com valores singulares $a=4$, $b=9$ e $c=7$ a norma de operador é $\max(4,9,7)=9$. Para valores singulares $sp$ e $sq$ com escala $s=7$ e catetos pitagóricos $(p,q)=(9,40)$ com hipotenusa 41, a norma 2 de Schatten é $\sqrt{(7\cdot9)^2+(7\cdot40)^2}=7\sqrt{81+1600}=7\cdot41=287$. Os valores singulares são as raízes quadradas não negativas dos autovalores de $T^*T$.

## Teorema

As classes de Schatten satisfazem uma desigualdade de Hölder: para $1<p<\infty$ com expoente conjugado $q=p/(p-1)$, quaisquer $T\in S_p$ e $S\in S_q$ têm produto de classe traço $TS$ e $|\operatorname{tr}(TS)|\le\|T\|_p\|S\|_q$. Sob esse emparelhamento o dual de $S_p$ é isometricamente $S_q$ para $1<p<\infty$, o dual de $S_1$ é $B(H)$ sob o emparelhamento de traço, e o dual dos operadores compactos é $S_1$. Para $p=3$ o expoente conjugado é $q=3/2=1,50$; multiplicando por $m=8$ obtém-se 12,00.

## Dualidade e expoentes conjugados

### Esboço da prova

A desigualdade de Hölder segue escrevendo o emparelhamento de traço nas bases de valores singulares e aplicando a desigualdade de Hölder de dimensão finita às sequências $s_n(T)$ e $s_n(S)$, e então passando ao limite. O caso $p=q=2$ é a desigualdade de Cauchy-Schwarz para o produto interno de Hilbert-Schmidt.

## Exemplo resolvido

Em um espaço de dimensão finita todo operador pertence a todo $S_p$ para $1\le p\le\infty$, e as normas dependem de $p$: para a identidade em $\mathbb{C}^n$, $\|I\|_\infty=1$ enquanto $\|I\|_p=n^{1/p}$.

## Exemplos e encaixe

Em um espaço de Hilbert de dimensão infinita a inclusão é estrita: o operador diagonal com valores singulares $1/n$ pertence a $S_p$ precisamente quando $\sum n^{-p}<\infty$, o que vale para $p>1$ e falha para $p=1$. Assim ele é de Hilbert-Schmidt e está em todo $S_p$ com $p>1$, mas não é de classe traço. O operador $\operatorname{diag}(1/\sqrt n)$ também não é de Hilbert-Schmidt porque $\sum n^{-1}$ diverge, mas ainda é compacto. Valores singulares positivos não crescentes podem ser prescritos arbitrariamente sujeitos a $s_n\to0$ para compacidade, de modo que esses exemplos diagonais realizam todo o padrão de encaixe.

## Contraexemplo

O operador $T=\operatorname{diag}(1,1)$ em $\mathbb{C}^2$ é autoadjunto com norma de operador $\|T\|_\infty=1$, mas sua norma 2 de Schatten é $\sqrt{1^2+1^2}=\sqrt2>1$ e sua norma traço é 2. Assim, normas de Schatten diferentes não coincidem e a norma de operador não é igual à norma de Hilbert-Schmidt ou à norma traço. Em $\ell^2$ de dimensão infinita a identidade tem $\|I\|_\infty=1$ mas $\|I\|_p=\infty$ para todo $p$ finito, de modo que ela pertence a $S_\infty$ mas a nenhuma classe de Schatten finita.

### Erro comum

Tratar as classes de Schatten como iguais sem verificar a somabilidade, ou supor que $S_\infty$ consiste em operadores compactos. Por definição $S_\infty=B(H)$ inclui a identidade e todos os operadores limitados, enquanto os operadores compactos formam uma subclasse própria de $S_\infty$.

## Conceitos relacionados

Esta aula se baseia em operadores de classe traço, operadores de Hilbert-Schmidt e desigualdades de Hölder para sequências. Ela prepara a teoria Lp não comutativa, desigualdades de normas de Schatten e assintóticas de valores singulares.
