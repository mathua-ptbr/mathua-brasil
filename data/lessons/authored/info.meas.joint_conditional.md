# Entropia de Shannon conjunta e condicional

A entropia conjunta mede a incerteza total de um par aleatório, enquanto a entropia condicional mede a incerteza que permanece em uma variável após a observação da outra. As duas grandezas estão ligadas pela regra da cadeia e são os blocos de construção da informação mútua e da análise de canais.

## Entropia conjunta de um par aleatório

Seja $(X,Y)$ um par de variáveis aleatórias discretas em alfabetos finitos $\mathcal X$ e $\mathcal Y$ com função de probabilidade conjunta $p(x,y)$. A entropia de Shannon conjunta em bits é
$$H(X,Y) = -\sum_{x\in\mathcal X}\sum_{y\in\mathcal Y} p(x,y)\log_2 p(x,y).$$
Como $p(x,y)\le 1$, cada termo é não negativo, logo $H(X,Y)\ge 0$. A cota $H(X,Y)\le \log_2(|\mathcal X||\mathcal Y|)$ decorre da concavidade da entropia e é atingida exatamente quando o par é uniforme no alfabeto produto. A entropia conjunta é extensiva apenas para variáveis independentes; a dependência reduz o valor.

## Entropia condicional e a identidade da cadeia

Para $p(x)>0$, defina a entropia condicional
$$H(Y\mid X) = \sum_{x\in\mathcal X} p(x) H(Y\mid X=x) = -\sum_{x,y} p(x,y)\log_2\frac{p(x,y)}{p(x)}.$$
Somando e subtraindo $-\sum p(x,y)\log_2 p(x)$ obtém-se a identidade da cadeia $H(X,Y)=H(X)+H(Y\mid X)$. Equivalentemente, $H(Y\mid X)=H(X,Y)-H(X)$. A entropia condicional não é simétrica em geral: $H(Y\mid X)\ne H(X\mid Y)$, pois a marginal subtraída é diferente. Ela se anula se e somente se $Y$ é uma função determinística de $X$ no suporte.

## Tabelas conjuntas e cálculos resolvidos

A partir de uma tabela conjunta, calcule primeiro as somas das linhas $p_X(x)$ e as somas das colunas $p_Y(y)$. Em seguida, $H(X,Y)$ soma os quatro termos $-p(x,y)\log_2 p(x,y)$ e a condicional subtrai a entropia marginal apropriada. Por exemplo, com probabilidades $1/2,1/4,1/8,1/8$, a entropia conjunta é $0,5+0,5+0,375+0,375=1,75$ bits. A marginal $X$ assume valores com probabilidades $3/4$ e $1/4$, logo $H(X)=h_2(1/4)=0,811278$ bits e $H(Y\mid X)=1,75-0,811278=0,938722$ bits.

## Dedução

Parta de $H(X,Y)=-\sum_{x,y}p(x,y)\log_2 p(x,y)$ e substitua $p(x,y)=p(x)p(y\mid x)$. Separando o logaritmo, obtém-se
$$H(X,Y)=-\sum_{x,y}p(x,y)\log_2 p(x)-\sum_{x,y}p(x,y)\log_2 p(y\mid x).$$
A primeira soma é $H(X)$, pois somar $p(y\mid x)$ em $y$ resulta em um. A segunda soma é a entropia condicional média $H(Y\mid X)$. Portanto, $H(X,Y)=H(X)+H(Y\mid X)$, e subtraindo $H(X)$ obtém-se $H(Y\mid X)=H(X,Y)-H(X)$.

## Exemplo resolvido

Para a distribuição conjunta $p(0,0)=1/2$, $p(0,1)=1/4$, $p(1,0)=1/8$ e $p(1,1)=1/8$, calcule as entropias conjunta e condicional. A avaliação direta fornece
$$H(X,Y)=\tfrac12\cdot 1+\tfrac14\cdot 2+\tfrac18\cdot 3+\tfrac18\cdot 3=\tfrac74=1,75\text{ bits}.$$
A marginal de $X$ é $(3/4,1/4)$, logo $H(X)=h_2(1/4)=0,811278$ bits. A identidade da cadeia então fornece
$$H(Y\mid X)=H(X,Y)-H(X)=1,75-0,811278=0,938722\text{ bits}.$$
Verificando linha por linha: a linha $X=0$ tem lei condicional $(2/3,1/3)$ com entropia $h_2(1/3)=0,918296$ bits ponderada por $3/4$, resultando em 0,688722, enquanto a linha $X=1$ é uniforme com entropia 1 bit ponderada por $1/4$, resultando em 0,25. A soma é novamente 0,938722 bits, então os dois métodos concordam.

## Contraexemplo

A identidade $H(X,Y)=H(X)+H(Y\mid X)$ exige a marginal correta do lado direito. Na mesma tabela, $H(X,Y)-H(Y)=1,75-0,954434=0,795566$ bits, que é $H(X\mid Y)$ e não $H(Y\mid X)=0,938722$ bits. Subtrair a marginal errada calcula silenciosamente a entropia condicional errada, pois o condicionamento não é simétrico.

### Erro comum

Os estudantes frequentemente escrevem $H(Y\mid X)=H(X,Y)-H(X)$ e então substituem a marginal de $Y$ por engano, ou assumem $H(Y\mid X)=H(X\mid Y)$. Identifique sempre qual variável está sendo condicionada e subtraia a entropia da variável condicionante.

## Conceitos relacionados

Esta aula se baseia na entropia de uma variável aleatória discreta e fornece a notação para regras da cadeia, informação mútua e capacidade de canal.
