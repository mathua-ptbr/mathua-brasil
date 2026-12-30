# Medidas a valores de projeção

Uma medida a valores de projeção associa uma projeção ortogonal a cada conjunto de Borel, de modo que conjuntos disjuntos recebem projeções ortogonais e uniões enumeráveis somam fortemente. Ela codifica a resolução espectral de um operador autoadjunto ou normal e se comporta como uma medida a valores vetoriais no reticulado das projeções.

## Medidas a valores de projeção e aditividade

Seja $H$ um espaço de Hilbert complexo e seja $(\Omega,\mathcal{B})$ um espaço mensurável.

## Teorema

Uma **medida a valores de projeção** (MVP) é uma aplicação $E:\mathcal{B}\to B(H)$ tal que $E(B)$ é uma projeção ortogonal para todo $B\in\mathcal{B}$, $E(\varnothing)=0$, $E(\Omega)=I$, e para toda sequência de conjuntos dois a dois disjuntos $B_n$ e todo $x\in H$ a série $E(\bigcup_n B_n)x=\sum_n E(B_n)x$ converge fortemente em $H$. As projeções $E(B)$ e $E(C)$ comutam para todos os conjuntos de Borel e satisfazem $E(B\cap C)=E(B)E(C)$ e $E(B\cup C)=E(B)+E(C)-E(B\cap C)$ quando $B\cap C$ é tratado. Para conjuntos disjuntos em um espaço de dimensão finita, os postos se somam: se $E$ e $F$ são conjuntos de Borel disjuntos com $\operatorname{rank}E(B)=a=7$ e $\operatorname{rank}E(C)=b=11$, então $\operatorname{rank}E(B\cup C)=a+b=18$.

### Esboço da demonstração

**Esboço da demonstração:** aplique a aditividade forte às funções indicadoras e use $E(B)E(C)=E(B\cap C)$, que segue testando a aditividade nas partições geradas por $B$ e $C$.

## Complemento e decomposição ortogonal

Como $\Omega$ é a união disjunta de $B$ e $\Omega\setminus B$, a identidade da MVP fornece $E(B)+E(\Omega\setminus B)=I$, logo $E(\Omega\setminus B)=I-E(B)$.

## Exemplo resolvido

Em um espaço de dimensão finita $\mathbb{C}^n$, se $\operatorname{rank}E(B)=r$ então $\operatorname{rank}E(\Omega\setminus B)=n-r$; com $n=26$ e $r=25$ o complemento tem posto 1. As imagens de $E(B)$ e $E(\Omega\setminus B)$ são ortogonais e geram $H$. Para um operador autoadjunto $A$ com medida espectral $E$, a projeção $E(B)$ é a projeção sobre o subespaço espectral associado ao conjunto de Borel $B$, e $A$ comuta com todo $E(B)$. Se $E$ é uma MVP e $f$ é uma função de Borel limitada, a integral $\int f\,dE$ é definida aproximando $f$ por funções simples e tomando limites fortes; isso recupera o cálculo funcional de Borel.

## Inclusão-exclusão para postos e interseções

Para dois conjuntos de Borel $B$ e $C$ a identidade $E(B\cup C)=E(B)+E(C)-E(B\cap C)$ implica a fórmula de postos $\operatorname{rank}E(B\cup C)=a+b-c$ quando os postos são $a=\operatorname{rank}E(B)$, $b=\operatorname{rank}E(C)$ e $c=\operatorname{rank}E(B\cap C)$ em dimensão finita. O posto da interseção satisfaz $c\le\min(a,b)$ e o posto da união satisfaz $a+b-c\le n$. Com $n=14$, $a=1$, $b=8$ e $c=1$ a união tem posto $1+8-1=8$. Essas identidades de postos são o análogo em espaço de Hilbert da inclusão-exclusão para conjuntos finitos e são válidas porque as projeções espectrais de uma MVP formam uma álgebra booleana de projeções que comutam. Em dimensão infinita uma MVP pode ter projeções de posto finito ou de posto infinito, e o traço de $E(B)$ é definido apenas quando ela é de classe traço.

## Contraexemplo

Sejam $P_1$ e $P_2$ a mesma projeção ortogonal sobre o eixo $x$ em $\mathbb{R}^2$, e associe $P_1$ a um conjunto de Borel $B_1$ e $P_2$ a um conjunto de Borel disjunto $B_2$. Essa associação não é uma medida a valores de projeção: conjuntos disjuntos devem receber projeções ortogonais, mas $P_1P_2=P_1\ne0$, e a aditividade exigiria que uma projeção de posto 2 $P_1+P_2$ satisfizesse $(P_1+P_2)^2=P_1+P_2$, o que falha. A escolha de projeções em conjuntos disjuntos é, portanto, restringida pela ortogonalidade e pela aditividade, não sendo arbitrária.

### Erro comum

Supor que conjuntos disjuntos precisam apenas de projeções distintas em vez de ortogonais, ou omitir o termo de interseção na fórmula da união quando os conjuntos se sobrepõem. Uma MVP é uma medida fortemente enumeravelmente aditiva cujos valores são projeções ortogonais, de modo que as identidades de interseção e complemento decorrem da aditividade e devem ser verificadas.

## Conceitos relacionados

Esta aula se baseia no Teorema espectral para operadores autoadjuntos limitados e operadores normais. Ela prepara o Teorema de Stone, o cálculo funcional de Borel e os observáveis da mecânica quântica.
