# Tempo de vida futuro discreto e esperança de vida

Muitos contratos de seguro de vida pagam benefícios apenas no final de um ano de apólice, então os atuários acompanham os anos completos vividos em vez do tempo contínuo exato. O tempo de vida futuro discreto $K_x$ é a parte inteira de $T_x$, e sua distribuição do tipo geométrica sob sobrevivência anual constante transforma somas de contingências de vida em séries geométricas finitas ou infinitas. A esperança e a variância de $K_x$ são a base das fórmulas de seguros de vida inteira e temporário.

## Função de probabilidade do tempo de vida discreto

Seja $K_x=\lfloor T_x\rfloor$ o número de anos futuros completos vividos por uma vida com idade $x$, de modo que $K_x=k$ significa que a morte ocorre entre as idades $x+k$ e $x+k+1$. A função de probabilidade é $\Pr(K_x=k)={}_k p_x\,q_{x+k}$ para $k=0,1,2,\dots$, obtida sobrevivendo $k$ anos e então morrendo no ano seguinte. Se a sobrevivência anual é uma constante $p$ independente da idade, então $\Pr(K_x=k)=p^k(1-p)$ para $k\ge0$, a distribuição geométrica nos inteiros não negativos. Sua probabilidade de cauda é $\Pr(K_x\ge k)=p^k$, coincidindo com ${}_k p_x$.

## Esperança de vida discreta temporária como soma de sobrevivência

A esperança de vida discreta é $e_x=\mathrm{E}[K_x]=\sum_{k=0}^\infty k\,p^k(1-p)=\sum_{k=1}^\infty p^k=p/(1-p)$ quando $p$ é constante e $0\le p<1$. De modo mais geral, para qualquer sequência de sobrevivência usa-se a identidade da soma de sobrevivência $e_x=\sum_{k=1}^\infty {}_k p_x$, que decorre de somar $k\Pr(K=k)$ por partes. Em um horizonte finito $n$, a esperança discreta temporária é $e_{x:\overline{n}|}=\sum_{k=1}^n {}_k p_x$; com sobrevivência constante, isso é a soma geométrica $p(1-p^n)/(1-p)$. Se um benefício é limitado a $n$ anos, truncar a soma em $n$ leva em conta a probabilidade de sobreviver além do prazo.

## Variância do tempo de vida discreto

O segundo momento de um tempo de vida discreto geométrico é $\mathrm{E}[K^2]=\sum_{k=0}^\infty k^2 p^k(1-p)=p(1+p)/(1-p)^2$, então a variância é $\mathrm{E}[K^2]-(\mathrm{E}[K])^2=p/(1-p)^2$. A variância cresce acentuadamente à medida que $p$ se aproxima de um, porque caudas longas se tornam cada vez mais frequentes enquanto a média $p/(1-p)$ também cresce. Para mortalidade geral não constante, a recursão fornece $\mathrm{E}[K_x]=p_x(1+\mathrm{E}[K_{x+1}])$ e $\mathrm{E}[K_x^2]=p_x(1+2\mathrm{E}[K_{x+1}]+\mathrm{E}[K_{x+1}^2])$, que são úteis quando uma tábua de mortalidade fornece probabilidades de sobrevivência ano a ano.

## Definição e notação

Para uma vida com idade $x$, seja $K_x=\lfloor T_x\rfloor$ o tempo de vida futuro discreto, assumindo valores nos inteiros não negativos. Sua função de probabilidade é $\Pr(K_x=k)={}_k p_x\,q_{x+k}$ para $k=0,1,2,\dots$, com $q_{x+k}>0$ nas idades em que a morte pode ocorrer. A esperança discreta é $e_x=\mathrm{E}[K_x]=\sum_{k=1}^\infty {}_k p_x$ (finita quando a esperança de vida é finita), e a esperança discreta temporária ao longo de $n$ anos é $e_{x:\overline{n}|}=\sum_{k=1}^n {}_k p_x$. A variância é definida apenas quando $\mathrm{E}[K_x^2]$ é finito.

## Hipóteses e escopo

- A variável discreta assume que benefícios e mudanças de estado ocorrem em fronteiras de anos inteiros, então o momento fracionário do ano é ignorado por $K_x$.
- Para as fórmulas geométricas, a sobrevivência anual $p$ deve ser constante ao longo dos anos e satisfazer $0\le p<1$; o caso $p=1$ dá esperança infinita.
- As somas temporárias exigem que $n$ seja um inteiro não negativo e truncam a soma de sobrevivência após $n$ termos.
- Momentos finitos exigem que a cauda de sobrevivência decaia rápido o suficiente; uma cauda geométrica tem momentos finitos de toda ordem para $p<1$.

## Dedução

Por definição, $K_x=k$ exatamente quando a vida sobrevive $k$ anos completos e então morre antes de completar o ano $k+1$, então $\Pr(K_x=k)={}_k p_x\,q_{x+k}$. Se $p$ é constante, ${}_k p_x=p^k$ e $q_{x+k}=1-p$, dando $\Pr(K_x=k)=p^k(1-p)$. Para a média, $\sum_{k=0}^\infty k p^k(1-p)=(1-p)\frac{p}{(1-p)^2}=p/(1-p)$ usando a identidade da derivada da série geométrica; alternativamente $\mathrm{E}[K_x]=\sum_{k\ge1}\Pr(K_x\ge k)=\sum_{k\ge1}p^k=p/(1-p)$. O segundo momento usa $\sum k^2p^k(1-p)=p(1+p)/(1-p)^2$, e subtrair o quadrado da média deixa $p/(1-p)^2$. Para a soma temporária, $\sum_{k=1}^n p^k=p(1-p^n)/(1-p)$ para $p\ne1$.

## Exemplo resolvido

Seja a sobrevivência anual constante em $p=0,90$ para uma vida com idade 50. A probabilidade de que $K_{50}=3$ é $p^3(1-p)=0,9^3(0,1)=0,0729$. A esperança de vida discreta é $e_{50}=0,9/0,1=9,0$ anos, enquanto a esperança completa sob a mesma aproximação geométrica do tipo exponencial seria maior em cerca de meio ano. A esperança discreta temporária ao longo de 10 anos é $e_{50:\overline{10}|}=0,9(1-0,9^{10})/0,1=0,9(1-0,3486784401)/0,1=5,861894$ anos. A variância é $\mathrm{Var}(K_{50})=0,9/(0,1)^2=90$, então o desvio padrão é de aproximadamente 9,49 anos.

## Contraexemplo

As fórmulas geométricas falham quando a sobrevivência anual varia com a idade. Suponha que uma vida com idade 60 tenha sobrevivência 0,99 no primeiro ano e 0,50 no segundo, com morte certa até o terceiro. Então as probabilidades verdadeiras são $\Pr(K=0)=0,01$, $\Pr(K=1)=0,99(0,01)=0,0099$ e $\Pr(K=2)=0,99(0,50)=0,495$, então a média é $0,0099+0,99=0,9999$ anos. Usar um modelo geométrico ajustado à sobrevivência do primeiro ano $p=0,99$ daria média 99 anos, um exagero grosseiro porque ignora o aumento acentuado da mortalidade no segundo ano. Outro caso extremo é $p=1$, em que $K_x$ tem média infinita e a fórmula $p/(1-p)$ divide por zero.

## Erro comum

Um erro persistente é confundir $K_x$ com $T_x$ e usar a fórmula da esperança completa no lugar da soma discreta, ou calcular $\Pr(K=k)$ como $p^k$ em vez de $p^k(1-p)$. O fator $1-p$ ausente deixa uma sequência que soma $1/(1-p)$ em vez de um. Um segundo erro é truncar uma anuidade temporária sem ajustar o pagamento final: a soma $\sum_{k=1}^n p^k$ corresponde a pagamentos contingentes à sobrevivência ao longo de cada um dos $n$ anos e não é igual a $n p^n$.

## Conceitos relacionados

Esta aula se baseia em Variável aleatória do tempo de vida futuro e probabilidades de sobrevivência. Ela fornece a base para Tábuas de mortalidade e contagens de sobrevivência pela raiz.
