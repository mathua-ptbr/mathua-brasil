# Informação mútua e simetria

A informação mútua quantifica quantos bits de uma variável são revelados ao observar outra. Ela é simétrica, não negativa e igual à divergência entre uma lei conjunta e o produto de suas marginais.

## Definição e simetria da informação mútua

Para variáveis discretas $X$ e $Y$ com suportes finitos e lei conjunta $p(x,y)$, a informação mútua é
$$I(X;Y)=D(p_{XY}\Vert p_Xp_Y)=\sum_{x,y}p(x,y)\log_2\frac{p(x,y)}{p(x)p(y)}.$$
Ela satisfaz as identidades equivalentes $I(X;Y)=H(X)+H(Y)-H(X,Y)=H(X)-H(X\mid Y)=H(Y)-H(Y\mid X)$. Trocar $x$ e $y$ deixa a soma inalterada, logo $I(X;Y)=I(Y;X)$. A desigualdade de Gibbs fornece $I(X;Y)\ge 0$, com igualdade se e somente se $p(x,y)=p(x)p(y)$ para todo par, o que é a independência.

## Informação mútua a partir de tabelas conjuntas

Dada uma tabela conjunta, calcule as somas das linhas $p_X$ e as somas das colunas $p_Y$ antes de avaliar os termos logarítmicos. Para um bit justo transmitido por um canal binário simétrico com probabilidade de cruzamento $\epsilon$, a saída também é justa, então
$$I(X;Y)=1-h_2(\epsilon).$$
Em $\epsilon=1/4$ isso vale $1-h_2(1/4)=1-0,811278=0,188722$ bits. Se o canal é sem ruído, $I=1$ bit, e se a saída é independente da entrada, $I=0$ bit. Em uma tabela $2\times 2$ a soma tem quatro termos e cada célula de probabilidade zero contribui com zero pela convenção $0\log_2 0=0$.

## Regra da cadeia e decomposição condicional

Condicionar a uma variável transforma a informação conjunta em uma cadeia de termos de uma única variável:
$$I(X;Y,Z)=I(X;Y)+I(X;Z\mid Y).$$
Equivalentemente, $I(X;Z\mid Y)=I(X;Y,Z)-I(X;Y)$. Quando $Y$ e $Z$ são condicionalmente independentes dado $X$, o segundo termo é zero. A informação mútua também obedece $I(X;Y)=H(Y)-H(Y\mid X)$, de modo que conhecer $H(Y)$ e a incerteza residual determina a informação revelada e vice-versa.

## Dedução

Comece de $I(X;Y)=\sum_{x,y}p(x,y)\log_2[p(x,y)/(p(x)p(y))]$. Substituir $p(x,y)=p(x)p(y\mid x)$ cancela $p(x)$ e fornece
$$I(X;Y)=\sum_{x,y}p(x,y)\log_2\frac{p(y\mid x)}{p(y)}=H(Y)-H(Y\mid X).$$
A soma que define a informação mútua é simétrica em $x$ e $y$, logo $I(X;Y)=I(Y;X)$. Combinar as duas formas condicionais dá $I(X;Y)=H(X)+H(Y)-H(X,Y)$. A desigualdade de Gibbs aplicada a $D(p_{XY}\Vert p_Xp_Y)$ fornece $I(X;Y)\ge0$, com igualdade se e somente se $p(x,y)=p(x)p(y)$ em todos os pontos.

## Exemplo resolvido

Seja $X$ uma entrada binária justa e seja $Y$ a saída de um canal binário simétrico com probabilidade de cruzamento $1/4$. Então $P(Y=1)=1/2$ e $H(Y)=1$ bit. A entropia condicional é
$$H(Y\mid X)=\tfrac12 h_2(1/4)+\tfrac12 h_2(1/4)=h_2(1/4)=0,811278\text{ bits}.$$
Portanto $I(X;Y)=H(Y)-H(Y\mid X)=1-0,811278=0,188722$ bits. Equivalentemente, as quatro probabilidades conjuntas são $3/8,1/8,1/8,3/8$, e somar $p(x,y)\log_2(p(x,y)/(p_X(x)p_Y(y)))$ fornece o mesmo valor. A simetria é visível porque trocar os papéis de entrada e saída mantém a matriz do canal equilibrada.

## Contraexemplo

Correlação zero não implica informação mútua zero. Seja $X$ uniforme em $\{-1,0,1\}$ e defina $Y=X^2$. Então $\mathbb E[XY]=0$, logo a covariância é zero, mas $Y$ é função de $X$ e $H(Y)=h_2(1/3)=0,918296$ bits, enquanto $H(Y\mid X)=0$. Assim, $I(X;Y)=0,918296$ bits, o que refuta a afirmação de que variáveis não correlacionadas são independentes.

### Erro comum

Os estudantes às vezes escrevem $I(X;Y)=H(X)+H(Y)-H(X,Y)$ e então somam as entropias mesmo quando as variáveis são dependentes, ou confundem informação mútua com correlação de Pearson. A informação mútua é não negativa em bits e se anula exatamente na independência, enquanto covariância zero é apenas uma condição necessária para independência quando as variáveis são gaussianas.

## Conceitos relacionados

Esta aula se apoia em entropia conjunta e condicional e se conecta à divergência KL, à informação mútua condicional e à desigualdade de processamento de dados.
