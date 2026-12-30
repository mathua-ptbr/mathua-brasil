# Anuidades vitalícias antecipadas e anuidades postecipadas

Uma anuidade vitalícia converte um montante único em um fluxo de pagamentos condicionado à sobrevivência. Pagamentos no início de cada ano definem uma anuidade antecipada, enquanto pagamentos no final de cada ano definem uma anuidade postecipada. O valor presente atuarial de ambas é uma soma de sobrevivência descontada; a única diferença entre elas é o momento do primeiro pagamento, o que faz com que a anuidade postecipada seja exatamente um pagamento menor que a anuidade antecipada.

## Valor presente da anuidade vitalícia antecipada

Uma anuidade vitalícia antecipada sobre uma vida com idade $x$ paga uma unidade nos instantes $0,1,2,\dots$ desde que a vida sobreviva a cada data de pagamento. Seu valor presente é $Y=\sum_{k=0}^{K_x}v^k$ e seu valor presente atuarial é $\ddot a_x=\mathrm{E}[Y]=\sum_{k=0}^\infty v^k\,{}_k p_x$. Sob sobrevivência anual constante $p$, isto é $\sum_{k=0}^\infty(pv)^k=1/(1-pv)$ para $0\le p<1$ e $i>-1$. Para $p=0,9$ e $i=0,05$, $pv=6/7$ e $\ddot a_x=7$. A anuidade antecipada inclui um pagamento na emissão, de modo que mesmo que a morte ocorra no primeiro ano o segurado já recebeu um pagamento.

## Anuidade postecipada a partir da antecipada

Uma anuidade vitalícia postecipada paga uma unidade nos instantes $1,2,3,\dots$ enquanto a vida sobreviver. Seu valor presente é $\sum_{k=1}^{K_x}v^k$, logo seu valor presente atuarial é $a_x=\ddot a_x-1$ porque a única diferença em relação à anuidade antecipada é o pagamento certo no instante zero. Sob sobrevivência constante, $a_x=pv/(1-pv)$. Com $p=0,9$, $i=0,05$, $a_x=6$. Equivalentemente, $a_x=v({}_1 p_x)(1+\ddot a_{x+1})$; sob sobrevivência constante isto se torna $vp(1/(1-pv))=pv/(1-pv)$.

## Anuidade vitalícia temporária antecipada

Uma anuidade vitalícia temporária antecipada de prazo $n$ paga uma unidade nos instantes $0,1,\dots,n-1$ enquanto a vida sobreviver, dando $\ddot a_{x:\overline{n}|}=\sum_{k=0}^{n-1}v^k{}_k p_x$. Sob sobrevivência constante, isto é $(1-(pv)^n)/(1-pv)$. Para $p=0,9$, $i=0,05$, $n=10$, $(pv)^{10}=(6/7)^{10}=0,214058$ e $\ddot a_{x:\overline{10}|}=7(1-0,214058)=5,501592$. Quando $n\to\infty$, a anuidade temporária se aproxima da anuidade vitalícia antecipada, e quando $n=1$ ela paga apenas o pagamento de emissão de uma unidade.

## Definição e notação

Para uma vida com idade $x$ e taxa de juros efetiva anual $i>-1$ com $v=1/(1+i)$, o valor presente atuarial da anuidade vitalícia antecipada é $\ddot a_x=\sum_{k=0}^\infty v^k{}_k p_x$, o da anuidade vitalícia postecipada é $a_x=\sum_{k=1}^\infty v^k{}_k p_x$, e o da anuidade temporária antecipada de $n$ anos é $\ddot a_{x:\overline{n}|}=\sum_{k=0}^{n-1}v^k{}_k p_x$. Para $n\ge1$, a soma temporária é finita sempre que $v$ e as probabilidades de sobrevivência estão bem definidas, enquanto as somas infinitas exigem convergência.

## Hipóteses e escopo

- Os valores dos pagamentos são nivelados e iguais a uma unidade, com pagamentos apenas enquanto o anuente estiver vivo na data de pagamento.
- Os pagamentos da anuidade antecipada ocorrem nos instantes $0,1,\dots$ e os da anuidade postecipada ocorrem nos instantes $1,2,\dots$ sem pagamento na emissão.
- A taxa de juros efetiva anual é constante e conhecida, e as probabilidades de sobrevivência são condicionais a estar vivo em cada data de pagamento.
- A forma fechada $1/(1-pv)$ exige sobrevivência anual constante $p$ com $0\le p<1$ e $i>-1$; em $p=1$ e $i=0$ a série diverge.

## Dedução

Para a anuidade antecipada, condicione ao número de pagamentos por sobrevivência: o pagamento no instante $k$ ocorre com probabilidade ${}_k p_x$ e tem valor presente $v^k$, então a linearidade da esperança dá $\ddot a_x=\sum_{k\ge0}v^k{}_k p_x$. Sob sobrevivência constante, ${}_k p_x=p^k$, e a série geométrica soma $1/(1-pv)$. A anuidade postecipada omite o pagamento no instante zero, logo $a_x=\sum_{k\ge1}v^k{}_k p_x=\ddot a_x-1=pv/(1-pv)$. A anuidade temporária antecipada trunca a mesma soma em $n$ pagamentos, dando a soma geométrica finita $(1-(pv)^n)/(1-pv)$.

## Exemplo resolvido

Seja $p=0,9$ e $i=0,05$, de modo que $v=20/21=0,952381$ e $pv=6/7=0,857143$. A anuidade vitalícia antecipada é $\ddot a_x=1/(1-6/7)=7,0$, e a anuidade vitalícia postecipada é $a_x=7-1=6,0$. Para uma anuidade temporária antecipada de dez anos, $(6/7)^{10}=0,214058$, logo $\ddot a_{x:\overline{10}|}=7(1-0,214058)=5,501592$. Como verificação, a diferença entre a anuidade antecipada de dez anos e a infinita é $7-5,501592=1,498408=7(0,214058)$, o valor descontado dos pagamentos após o décimo ano.

## Contraexemplo

A relação $a_x=\ddot a_x-1$ pressupõe que ambas as anuidades têm as mesmas hipóteses de mortalidade e juros e diferem apenas no momento do primeiro pagamento. Se uma anuidade postecipada tiver um período de pagamento garantido mais longo ou uma indexação diferente, subtrair um é inválido. Outra falha é usar $1/(1-pv)$ quando $p=1$ e $i=0$: então $v=1$ e $pv=1$, de modo que a série geométrica diverge e o valor presente atuarial é infinito. Mesmo com $p<1$, se a taxa de juros for negativa o suficiente para que $pv\ge1$, a soma pode divergir ou mudar de sinal, então a condição $pv<1$ deve ser verificada.

## Erro comum

Um erro comum é escrever a anuidade postecipada como $\ddot a_x-1$ mas depois descontá-la novamente por $v$, ou esquecer que $a_x$ não é simplesmente $v\ddot a_x$. Sob sobrevivência constante, $v\ddot a_x=vp/(1-pv)=a_x$, então ambas coincidem nesse caso, mas para mortalidade geral $v\ddot a_x=v\sum_{k\ge0}v^k{}_k p_x=\sum_{k\ge0}v^{k+1}{}_k p_x$, enquanto $a_x=\sum_{k\ge1}v^k{}_k p_x$; os coeficientes diferem no instante $k$ pela sobrevivência da emissão até $k$ versus pagar em $k$ e incluir a mortalidade entre os instantes. A relação correta para mortalidade geral é $a_x=\ddot a_x-1$.

## Conceitos relacionados

Esta aula se baseia em Valor presente do seguro de vida inteira. Ela fornece a base para Identidade anuidade-seguro e anuidades contínuas e Seguros e anuidades crescentes e decrescentes.
