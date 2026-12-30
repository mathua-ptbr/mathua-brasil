# Variância do valor presente de seguros e regra dos momentos

O valor presente atuarial de um seguro é uma variável aleatória porque o momento do óbito é incerto, de modo que a precificação e a avaliação de capital exigem tanto sua variância quanto sua média. A regra dos momentos calcula momentos de ordem superior de um benefício descontado avaliando a mesma função de seguro com um fator de desconto modificado. Para seguros de vida inteira e temporários, isso converte os cálculos de variância em duas avaliações de uma série geométrica.

## Segundo momento do valor presente de seguro de vida inteira

Para um benefício unitário de vida inteira $Z=v^{K_x+1}$, o segundo momento é $\mathrm{E}[Z^2]=\mathrm{E}[(v^2)^{K_x+1}]$. Substituir $v$ por $v^2$ na fórmula de vida inteira é a regra dos momentos: $\mathrm{E}[Z^2]=qv^2/(1-pv^2)$ sob sobrevivência constante $p$, desde que $p v^2<1$. Equivalentemente, o segundo momento é igual ao valor do seguro de vida inteira avaliado à taxa de juros ajustada $i^{(2)}=(1+i)^2-1$, pois $(1+i^{(2)})^{-1}=v^2$. Com $p=0,9$, $i=0,05$, $v=20/21$, $v^2=0,907029$ e $\mathrm{E}[Z^2]=40/81=0,493827$.

## Variância do valor presente de seguro de vida inteira

A variância é o segundo momento menos o quadrado da média: $\operatorname{Var}(Z)=\mathrm{E}[Z^2]-(\mathrm{E}[Z])^2$. Com $p=0,9$ e $i=0,05$, $A_x=qv/(1-pv)=2/3$ e $\mathrm{E}[Z^2]=40/81$, logo $\operatorname{Var}(Z)=40/81-4/9=40/81-36/81=4/81=0,049383$. Equivalentemente, a variância é $0,493827-(0,666667)^2=0,493827-0,444444=0,049383$. O cálculo mostra que o segundo momento é maior que o quadrado da média, como exigido para uma variância positiva, e o desvio padrão é $\sqrt{4/81}=2/9=0,222222$.

## Variância de seguro temporário com escala do benefício

Para um benefício de $B$, o valor presente é $BZ$, de modo que a variância escala por $B^2$ e não por $B$. Para um seguro temporário de $n$ anos, $Z=v^{K_x+1}\mathbf{1}_{K_x<n}$, o primeiro momento é $E_1=qv(1-(pv)^n)/(1-pv)$ e o segundo momento é $E_2=qv^2(1-(pv^2)^n)/(1-pv^2)$. Portanto, $\operatorname{Var}(BZ)=B^2(E_2-E_1^2)$; com $B=1.000$, $p=0,9$, $i=0,05$ e valores de vida inteira, a variância é $1.000^2(4/81)=49.382,72$. Observe que o fator de sobrevivência no segundo termo é $p v^2$, e não $p^2v^2$, porque a esperança de $Z^2$ mantém a distribuição de probabilidade enquanto eleva ao quadrado o fator de desconto.

## Definição e notação

Para uma variável aleatória de valor presente de seguro $Z$ com segundo momento finito, a variância é $\operatorname{Var}(Z)=\mathrm{E}[Z^2]-(\mathrm{E}[Z])^2$. A regra dos momentos afirma que, para qualquer inteiro $r\ge1$, $\mathrm{E}[Z^r]$ é obtido avaliando a mesma fórmula de valor presente de seguro com o fator de desconto $v^r=(1+i)^{-r}$ no lugar de $v$. Para um benefício $B$, $\operatorname{Var}(BZ)=B^2\operatorname{Var}(Z)$. A variância só é definida quando tanto o primeiro quanto o segundo momentos são finitos.

## Hipóteses e escopo

- As taxas de juros são determinísticas, de modo que o desconto é a única fonte de aleatoriedade financeira e a mortalidade é o único evento aleatório.
- As probabilidades de mortalidade permanecem inalteradas ao aplicar a regra dos momentos; apenas o fator de desconto é elevado a $r$.
- O segundo momento exige $p v^2<1$ para que a soma geométrica convirja, o que vale quando $|v|<1$ e $0\le p<1$.
- O valor e o momento do benefício são fixados pelo contrato e não dependem da trajetória da taxa de juros.

## Dedução

Para vida inteira $Z=v^{K_x+1}$, elevar ao quadrado dá $Z^2=(v^2)^{K_x+1}$. Tomar esperanças condicionais a $K_x=k$ e somar resulta em $\mathrm{E}[Z^2]=\sum_{k\ge0}(v^2)^{k+1}{}_k p_x q_{x+k}$. Sob sobrevivência constante, essa série geométrica é $qv^2/(1-pv^2)$. Subtrair $(qv/(1-pv))^2$ dá a variância. Para seguro temporário, o mesmo argumento restringe a soma a $k=0,\dots,n-1$, produzindo $qv^2(1-(pv^2)^n)/(1-pv^2)$. Multiplicar $Z$ por $B$ multiplica o quadrado por $B^2$, de modo que a variância escala por $B^2$.

## Exemplo resolvido

Use $p=0,9$ e $i=0,05$. O fator de desconto é $v=20/21=0,952381$, e a média é $A_x=qv/(1-pv)=2/3$. Para o segundo momento, $v^2=400/441=0,907029$ e $pv^2=0,816327$, logo $1-pv^2=0,183673=9/49$. Assim, $\mathrm{E}[Z^2]=(0,1)(0,907029)/(0,183673)=40/81=0,493827$. A variância é $40/81-4/9=4/81=0,049383$. Se o valor de face é $B=1.000$, a variância do valor presente do benefício é $1.000^2(4/81)=49.382,72$ e o desvio padrão é aproximadamente 222,22.

## Contraexemplo

Um uso incorreto comum é calcular o segundo momento elevando ao quadrado tanto as probabilidades de mortalidade quanto o fator de desconto, usando $p^2v^2$ no denominador ou $q^2$ no numerador. Isso calcularia a esperança de uma variável aleatória diferente e fornece a variância errada. Por exemplo, com $p=0,9$, $i=0,05$, substituir $p v^2$ por $p^2 v^2=0,734694$ dá um segundo momento de $0,090703/0,265306=0,341875$ em vez de $0,493827$. Outra falha ocorre se o momento do benefício depender das taxas de juros, como em um contrato de taxa variável; nesse caso, $Z$ não é simplesmente $Bv^{K+1}$ e a regra dos momentos com um único $v$ determinístico não se aplica.

## Erro comum

Um erro frequente é esquecer de elevar o benefício ao quadrado ao converter de uma variância unitária para um valor de face, usando $B\operatorname{Var}(Z)$ em vez de $B^2\operatorname{Var}(Z)$. Outro é confundir a variância do valor presente com a variância do tempo de vida discreto; $\operatorname{Var}(v^{K+1})$ não é $v^2\operatorname{Var}(K)$ porque a função de desconto é não linear. Por fim, subtrair $(\mathrm{E}[Z])^2$ de $\mathrm{E}[Z^2]$ deve usar a média não arredondada, e não um valor de exibição arredondado, para evitar variância artificialmente negativa ou inflada.

## Conceitos relacionados

Esta aula se baseia em Seguro temporário, dotal puro e dotal e Variância. Ela fornece a base para a variável aleatória de perda futura na emissão.
