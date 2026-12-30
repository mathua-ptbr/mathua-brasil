# Topologia fraca-estrela

A topologia fraca-estrela em um espaço dual $X^*$ é a topologia da convergência pontual em $X$, gerada pelos funcionais de avaliação $f\mapsto f(x)$ para $x\in X$. Ela é mais fraca que a topologia fraca de $X^*$ e é a topologia natural para o teorema de Banach-Alaoglu.

## Funcionais de avaliação e a topologia fraca-estrela

Seja $X$ um espaço normado com dual $X^*$. Para cada $x\in X$, a aplicação de avaliação $\operatorname{ev}_x:X^*\to\mathbb{F}$ é dada por $\operatorname{ev}_x(f)=f(x)$. A topologia fraca-estrela $\sigma(X^*,X)$ é a topologia inicial gerada por todos os $\operatorname{ev}_x$ com $x\in X$. As vizinhanças básicas de $f_0$ têm a forma $\{f\in X^*:|f(x_i)-f_0(x_i)|<\varepsilon\text{ para }i=1,\dots,k\}$ com um número finito de $x_i\in X$. Como $X$ separa pontos de $X^*$ pela definição do dual, essa topologia é de Hausdorff. Uma rede $(f_\alpha)$ converge na topologia fraca-estrela para $f$ se, e somente se, $f_\alpha(x)\to f(x)$ para todo $x\in X$. Como $\operatorname{ev}_x$ é contínuo na norma, $\sigma(X^*,X)\subseteq\sigma(X^*,X^{**})$, e a inclusão é estrita a menos que $X$ seja reflexivo.

## Seminormas fraca-estrela e conjuntos limitados

A topologia $\sigma(X^*,X)$ é localmente convexa e é gerada pelas seminormas $p_x(f)=|f(x)|$ para $x\in X$.

## Teorema

Um conjunto $B\subseteq X^*$ é limitado na topologia fraca-estrela exatamente quando é limitado na norma.

### Esboço da demonstração

O princípio da limitação uniforme converte as cotas pontuais $\sup_{f\in B}|f(x)|<\infty$ para cada $x\in X$ em $\sup_{f\in B}\|f\|<\infty$.

## Exemplo resolvido

A convergência fraca-estrela não implica convergência na norma: em $\ell^1=c_0^*$, a base canônica $e_n$ satisfaz $e_n(x)=x_n\to0$ para todo $x\in c_0$, mas $\|e_n\|_1=1$. Esse exemplo é o teste mais claro de que a convergência fraca-estrela é pontual em $X$, e não uniforme na bola unitária de $X$.

## Pontos extremos das bolas unitárias duais

A bola unitária de $(\mathbb{R}^n,\|\cdot\|_1)^*$ é a bola $\ell^\infty$ $\{f:|f_i|\le1\}$. Seus pontos extremos são os $2^n$ vetores de sinais com cada coordenada igual a $+1$ ou $-1$, pois uma coordenada com $|f_i|<1$ pode ser perturbada em ambas as direções e ainda permanecer na bola. Para $n=6$, a contagem é $2^6=64$; para $n=9$, é 512. Uma bola de raio $m>0$ é a imagem da bola unitária pela multiplicação por escalar, então tem os mesmos pontos extremos e apenas suas coordenadas mudam. De modo mais geral, para um dual $X^*$ de dimensão finita, os pontos extremos da bola unitária dual são os padrões de sinais que normam, determinados pela bola unitária de $X$.

## Contraexemplo

Considere $\ell^1$ como o dual de $c_0$ com o emparelhamento $\sum x_n y_n$. A sequência $e_n$ converge na topologia fraca-estrela para 0, pois para todo $x\in c_0$ sua $n$-ésima coordenada tende a 0. Ela não converge na norma, já que $\|e_n\|_1=1$. Isso mostra que a topologia fraca-estrela é genuinamente mais fraca que a topologia da norma, mesmo em um espaço dual separável.

### Erro comum

Supor que a topologia fraca-estrela em $X^*$ sempre coincide com sua topologia fraca, ou concluir que a convergência pontual em um subconjunto denso de $X$ é suficiente para todo $X$. A igualdade com a topologia fraca vale precisamente quando $X$ é reflexivo, enquanto a convergência fraca-estrela deve ser verificada em todo $x\in X$.

## Conceitos relacionados

Esta aula se apoia em Pares duais e Topologia fraca. Ela prepara Banach-Alaoglu, Krein-Milman e a transformada de Gelfand em álgebras de Banach comutativas.
