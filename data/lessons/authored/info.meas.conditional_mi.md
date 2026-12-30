# Informação mútua condicional e regra da cadeia

A informação mútua condicional mede a informação compartilhada por duas variáveis depois que uma terceira variável é fixada. É a quantidade central na regra da cadeia para informação mútua e na condição de Markov para a desigualdade de processamento de dados.

## Definição de informação mútua condicional

Para variáveis discretas com $p(z)>0$, defina
$$I(X;Y\mid Z)=\sum_{x,y,z}p(x,y,z)\log_2\frac{p(x,y\mid z)}{p(x\mid z)p(y\mid z)}.$$
Para cada $z$ fixado, isso é uma informação mútua comum entre as leis condicionais, de modo que $I(X;Y\mid Z)=\sum_z p(z) I(X;Y\mid Z=z)\ge 0$. Também é igual a $H(X\mid Z)-H(X\mid Y,Z)$ e a $H(Y\mid Z)-H(Y\mid X,Z)$. Condicionada a um evento de probabilidade zero, a expressão não é definida na forma elementar e é tratada por distribuições condicionais regulares.

## Simetria e expansão em entropias

Expandindo a definição, mostra-se que $I(X;Y\mid Z)=I(Y;X\mid Z)$. Usando a regra da cadeia duas vezes, obtém-se a forma simétrica em entropias
$$I(X;Y\mid Z)=H(X\mid Z)+H(Y\mid Z)-H(X,Y\mid Z).$$
Somando e subtraindo $H(Z)$, isso se converte na expansão em entropias conjuntas
$$I(X;Y\mid Z)=H(X,Z)+H(Y,Z)-H(X,Y,Z)-H(Z).$$
Todos os quatro termos de entropia são finitos para alfabetos finitos, de modo que o valor é determinado por qualquer conjunto consistente de avaliações de entropia.

## Regras da cadeia e consequências de Markov

A regra da cadeia para informação mútua é $I(X;Y,Z)=I(X;Y)+I(X;Z\mid Y)$ e, simetricamente, $I(X;Y,Z)=I(X;Z)+I(X;Y\mid Z)$. Se $X$ e $Z$ são condicionalmente independentes dado $Y$, escrito $X-Y-Z$ na ordem de Markov, então $I(X;Z\mid Y)=0$ e $I(X;Z)\le I(X;Y)$. A informação condicional pode ser maior ou menor que o valor incondicional; condicionar a uma variável que mistura dois sinais independentes pode revelar dependência que estava previamente oculta.

## Dedução

Escreva a razão condicional como $p(x,y\mid z)/(p(x\mid z)p(y\mid z))=p(x,y,z)p(z)/(p(x,z)p(y,z))$ e tome a esperança em relação a $p(x,y,z)$. Os logaritmos cancelam os termos de normalização e se reagrupam em termos de entropia, dando
$$I(X;Y\mid Z)=H(X,Z)+H(Y,Z)-H(X,Y,Z)-H(Z).$$
Equivalentemente, $H(X\mid Z)-H(X\mid Y,Z)=[H(X,Z)-H(Z)]-[H(X,Y,Z)-H(Y,Z)]$, que é a mesma expansão. A simetria do logaritmo em $x$ e $y$ dá $I(X;Y\mid Z)=I(Y;X\mid Z)$.

## Exemplo resolvido

Sejam $X$ e $Y$ bits justos independentes e seja $Z=X\oplus Y$ a paridade deles. Então $H(X\mid Z)=1$ bit e $H(X\mid Y,Z)=0$ bits, pois $X=Y\oplus Z$ é determinado por $Y$ e $Z$. Logo
$$I(X;Y\mid Z)=H(X\mid Z)-H(X\mid Y,Z)=1-0=1\text{ bit}.$$
Em contraste, $X$ e $Y$ são independentes, de modo que $I(X;Y)=0$. O mesmo resultado segue da forma simétrica: $H(X\mid Z)+H(Y\mid Z)-H(X,Y\mid Z)=1+1-1=1$ bit. Esse exemplo também mostra que o condicionamento pode transformar informação mútua nula em um bit completo.

## Contraexemplo

O condicionamento nem sempre reduz a informação mútua. A construção da paridade acima tem $I(X;Y)=0$, mas $I(X;Y\mid Z)=1$ bit, refutando a afirmação $I(X;Y\mid Z)\le I(X;Y)$. A desigualdade de processamento de dados se aplica apenas sob a direção de uma cadeia de Markov e não a condicionamentos arbitrários.

### Erro comum

Um erro comum é tratar $I(X;Y\mid Z)$ como $I(X;Y)-I(X;Z)$ ou como um ajuste não positivo a $I(X;Y)$. A definição é uma esperança de informações mútuas condicionais e deve ser calculada a partir de termos condicionais ou de entropias conjuntas com as três variáveis consideradas.

## Conceitos relacionados

Esta aula se apoia em informação mútua e nas regras da cadeia e prepara a desigualdade de processamento de dados, a desigualdade de Fano e as recíprocas da codificação de canal.
