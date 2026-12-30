# Valor presente do seguro de vida inteira

O seguro de vida inteira promete um benefício pagável ao final do ano de apólice em que ocorrer o óbito, sempre que este ocorrer, de modo que a seguradora enfrenta um sinistro com probabilidade um. O valor presente atuarial dessa promessa é o benefício descontado esperado, em que o desconto corre da emissão até o instante aleatório de morte. O seguro de vida inteira é o bloco de construção para contratos temporários, dotais e de rendas vitalícias, bem como para cálculos de prêmios e reservas.

## Valor presente do seguro de vida inteira a partir da sobrevivência geométrica

Seja o tempo de vida futuro discreto de uma vida com idade $x$ dado por $K_x$, com o benefício por morte pago no instante $K_x+1$. Para um benefício unitário, a variável aleatória do valor presente é $Z=v^{K_x+1}$, em que $v=1/(1+i)$ é o fator de desconto anual para a taxa de juros efetiva $i>-1$. O valor presente atuarial do seguro de vida inteira é $A_x=\mathrm{E}[Z]=\sum_{k=0}^\infty v^{k+1}\,{}_k p_x\,q_{x+k}$. Se a sobrevivência anual é constante $p$ e a probabilidade de morte é $q=1-p$, então ${}_k p_x=p^k$ e $A_x=qv\sum_{k=0}^\infty(pv)^k=qv/(1-pv)$, desde que $0\le p<1$. Para $p=0,9$ e $i=0,05$, $v=20/21$, $pv=6/7$ e $A_x=(0,1)(20/21)/(1/7)=2/3$.

## Identidade entre renda e seguro para a vida inteira

A renda vitalícia antecipada de vida inteira $\ddot a_x=\sum_{k=0}^\infty v^k\,{}_k p_x$ satisfaz a identidade entre renda e seguro $A_x=1-d\ddot a_x$ com $d=i/(1+i)$. Sob sobrevivência constante, $\ddot a_x=1/(1-pv)$, de modo que $A_x=1-(i/(1+i))/(1-pv)$ é igual a $qv/(1-pv)$ após eliminar os denominadores; para $p=0,9$, $i=0,05$, $\ddot a_x=7$ e $A_x=1-(1/21)(7)=2/3$. A identidade é o análogo discreto da relação contínua entre os valores de seguro e de renda: a renda paga uma unidade no início de cada ano enquanto a vida estiver viva, e o seguro paga uma unidade ao final do ano do óbito.

## Escalonamento do benefício para uma apólice de vida inteira

Para um capital segurado $B$, o prêmio único puro é $B A_x$, pois o valor presente escala linearmente com o benefício. Se o benefício é pago ao final do ano do óbito e o prêmio é um pagamento único na emissão, $B A_x$ também é o valor presente esperado do sinistro. Para $B=100.000$ com $p=0,9$ e $i=0,05$, o prêmio único é $100.000(2/3)=66.666,67$. Manter $B$ como fator separado facilita comparar apólices de tamanhos diferentes e adicionar coberturas adicionais ou carregamentos de despesas posteriormente.

## Definição e notação

Para uma vida com idade $x$, tempo de vida futuro discreto $K_x$ e taxa de juros efetiva anual $i>-1$, a variável aleatória do valor presente do seguro de vida inteira para um benefício unitário pago ao final do ano do óbito é $Z=v^{K_x+1}$ com $v=1/(1+i)$. Seu valor presente atuarial é $A_x=\mathrm{E}[Z]=\sum_{k=0}^\infty v^{k+1}\,{}_k p_x\,q_{x+k}$. Para um benefício de $B$, o prêmio único puro é $B A_x$. A soma exige que a série convirja, o que ocorre quando o fator de desconto efetivo e a cauda de mortalidade são tais que $\sum v^k\,{}_k p_x<\infty$.

## Hipóteses e escopo

- O benefício por morte é pago ao final do ano de apólice do óbito, não continuamente no instante da morte.
- A taxa de juros é constante e conhecida, de modo que um único fator de desconto $v=1/(1+i)$ se aplica a todos os anos.
- As probabilidades anuais de mortalidade são condicionais à sobrevivência ao início de cada ano de apólice.
- Para a forma fechada $qv/(1-pv)$, a sobrevivência anual $p$ é constante ao longo dos anos, $0\le p<1$, e $i>-1$ implica $0<v\le\infty$ com $pv<1$.

## Dedução

Partindo de $A_x=\mathrm{E}[v^{K_x+1}]$, condicione em $K_x=k$ para obter $\sum_{k\ge0}v^{k+1}\Pr(K_x=k)$ e substitua $\Pr(K_x=k)={}_k p_x\,q_{x+k}$. Sob sobrevivência constante, isso é $qv\sum_{k\ge0}(pv)^k$. A soma geométrica converge para $1/(1-pv)$ porque $0\le p<1$ e $0<v<1$ quando $i>0$, resultando em $A_x=qv/(1-pv)$. Para a identidade entre renda e seguro, escreva $1-v^{K_x+1}=(1-v)(1+v+\dots+v^{K_x})=d\,\ddot a_{\overline{K_x+1}|}$ e tome as esperanças: $1-A_x=d\,\mathrm{E}[\ddot a_{\overline{K_x+1}|}]=d\ddot a_x$. Resolvendo, obtém-se $A_x=1-d\ddot a_x$.

## Exemplo resolvido

Sejam $p=0,9$, $i=0,05$ e capital segurado $B=100.000$. O fator de desconto é $v=1/1,05=20/21=0,952381$, de modo que $pv=0,857143=6/7$ e $1-pv=1/7$. O valor unitário de vida inteira é $A_x=qv/(1-pv)=(0,1)(0,952381)/(0,142857)=0,666667$. O prêmio único para $B$ é $100.000(0,666667)=66.666,67$. Como verificação, $\ddot a_x=1/(1-pv)=7$ e $d=0,05/1,05=0,047619$, de modo que $1-d\ddot a_x=1-0,333333=0,666667$, concordando com a esperança direta.

## Contraexemplo

A fórmula $A_x=qv/(1-pv)$ falha se $p$ puder ser igual a um: então $1-pv=1-v=d>0$, mas $q=0$ e a soma $\sum(pv)^k$ diverge, dando $A_x=0$ pela fórmula, enquanto a variável aleatória $Z=v^{K_x+1}$ nunca se realiza porque a morte nunca ocorre. A fórmula também é inválida quando a mortalidade varia com a idade: com $q_{30}=0,01$ e $q_{31}=0,50$, usar um $p$ médio para dois anos produz um valor diferente de $v q_{30}+v^2p_{30}q_{31}$. Uma falha mais sutil é usar um valor de renda de uma tábua de mortalidade com uma taxa de juros de outra; a identidade $A_x=1-d\ddot a_x$ exige que ambos os valores venham da mesma lei de sobrevivência e da mesma taxa.

## Erro comum

Um erro comum é pagar o benefício no início do ano do óbito, descontando com $v^{K_x}$ em vez de $v^{K_x+1}$, o que superestima o valor presente em um ano inteiro de desconto. Outro erro é usar $q/(1-p)$ ou $q(1-v)/(1-pv)$ no lugar de $qv/(1-pv)$; este último omite o fator de desconto $v$ sobre o sinistro e é igual ao valor de um seguro pago imediatamente em vez de ao final do ano. Os estudantes também esquecem que um benefício de vida inteira certamente será pago eventualmente, de modo que o limite de $A_x$ quando $i\to0$ deve ser igual a um.

## Conceitos relacionados

Esta aula se apoia em Força de mortalidade e integração de risco e em Valor presente, rendas e valor presente líquido. Ela fornece a base para Seguros temporários, dotais puros e dotais, Rendas vitalícias antecipadas e postecipadas e Status de vidas conjuntas e último sobrevivente.
