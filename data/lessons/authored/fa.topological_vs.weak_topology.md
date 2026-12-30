# Topologia fraca

A topologia fraca em um espaço normado $X$ é a topologia mais grosseira que torna contínuo todo funcional linear contínuo. Ela é gerada pelo emparelhamento dual e é estritamente mais grosseira que a topologia da norma em dimensão infinita, de modo que é ideal para argumentos de compacidade, embora exija testes separados para a convergência em norma.

## Topologia fraca a partir de um emparelhamento dual

A topologia fraca $\sigma(X,X^*)$ em um espaço normado $X$ tem uma base de vizinhanças em $x_0$ formada por interseções finitas $\bigcap_{i=1}^k\{x\in X:|f_i(x-x_0)|<\varepsilon\}$ com $f_i\in X^*$ e $\varepsilon>0$. O número de funcionais $k$ pode depender da vizinhança escolhida, e todo conjunto aberto básico restringe apenas um número finito de direções. O teorema de Hahn-Banach garante que $X^*$ separa pontos, de modo que a topologia fraca é de Hausdorff. Um funcional linear é fracamente contínuo se, e somente se, é contínuo na norma. Um conjunto convexo é fechado na norma se, e somente se, é fracamente fechado, pela separação de Hahn-Banach; em contraste, a esfera unitária de um espaço de dimensão infinita é fechada na norma, mas não é fracamente fechada.

## Interseções finitas e seminormas fracas

Uma rede $(x_\alpha)$ converge fracamente para $x$ exatamente quando $f(x_\alpha)\to f(x)$ para todo $f\in X^*$. Trata-se de um quantificador sobre todos os funcionais: verificar a convergência em relação a um único funcional fixo ou a uma lista finita não é suficiente. Equivalentemente, a topologia localmente convexa é gerada pelas seminormas $p_f(x)=|f(x)|$ quando $f$ percorre $X^*$.

## Teorema

Em um espaço de dimensão finita, a topologia fraca é igual à topologia da norma.

### Esboço da demonstração

Se $\{e_1,\dots,e_n\}$ é uma base e $f_i$ são os funcionais coordenados, então $\max_i|f_i(x)|$ é uma norma equivalente à norma original, de modo que a topologia fraca é igual à topologia da norma. Nesse caso de dimensão finita, $k\le n$ funcionais bastam, porque os funcionais coordenados controlam todas as direções.

## Convergência fraca versus convergência em norma

Para $x\in\mathbb{R}^n$ com todas as $n$ coordenadas iguais a $a$, o quadrado da norma $\ell^1$ é $(na)^2$ e o quadrado da norma $\ell^2$ é $na^2$, de modo que a razão é $n$ para todo $a\ne0$; com $n=19$ e $a=8$, a razão é 19.

## Exemplo resolvido

No espaço de sequências $\ell^2$, a base canônica $e_n$ converge fracamente para 0, pois, para $f=(f_k)\in\ell^2$ fixo, temos $|\langle e_n,f\rangle|=|f_n|\to0$, já que $\sum|f_k|^2<\infty$. Para o vetor fixo $f=(7,1,-3,5)$, o emparelhamento em $n=2$ é 1. Com dois funcionais coordenados $f_1(x,y)=ax+by$ e $f_2(x,y)=cx+dy$, a seminorma fraca é $\max(|f_1(x)|,|f_2(x)|)$; para $a=-4$, $b=-2$, $c=-4$, $d=2$ e $x=(5,7)$, ela é igual a $\max(|-34|,|-6|)=34$.

## Contraexemplo

A sequência $e_n$ em $\ell^2$ satisfaz $\langle e_n,f\rangle\to0$ para todo $f\in\ell^2$, de modo que converge fracamente para 0. Sua norma é $\|e_n\|_2=1$ para todo $n$, portanto não converge em norma. Este é o contraexemplo padrão para a afirmação de que a convergência fraca e a convergência em norma coincidem em dimensão infinita.

### Erro comum

Verificar a convergência fraca em um único funcional contínuo, ou supor que uma sequência fracamente convergente deve ser limitada em norma e, em seguida, tratar limites fracos como limites em norma. Em um espaço de dimensão infinita, um limite fraco não precisa ser um limite em norma, embora toda sequência fracamente convergente seja limitada pelo princípio da limitação uniforme.

## Conceitos relacionados

Esta aula se baseia em Pares duais e convergência fraca em espaços métricos. Ela prepara o caminho para Topologia fraca-estrela, Alaoglu e espaços de Banach reflexivos.
