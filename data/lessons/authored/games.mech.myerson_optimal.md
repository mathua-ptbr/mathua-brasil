# Valorações virtuais e leilões ótimos de Myerson

A teoria dos leilões ótimos de Myerson caracteriza mecanismos que maximizam a receita para vender um objeto a licitantes com informação privada. O vendedor transforma o valor de cada licitante em uma valoração virtual que leva em conta a renda de informação necessária para induzir a revelação verídica. A alocação ótima concede o objeto à maior valoração virtual positiva e define um preço de reserva no ponto em que a valoração virtual cruza o zero.

## Valorações virtuais para tipos uniformes

Para um licitante cujo valor é uniforme em $[0,V]$, a função de distribuição acumulada é $F(v)=v/V$ e a densidade é $f(v)=1/V$. A valoração virtual é
$$\phi(v)=v-\frac{1-F(v)}{f(v)}=v-(V-v)=2v-V.$$
Por exemplo, com $V=100$ e valor $v=70$, a valoração virtual é $2(70)-100=40$. As valorações virtuais podem ser negativas para valores baixos; elas medem a receita marginal líquida da renda de informação paga ao licitante. Com essa regularidade, a valoração virtual é crescente no valor.

## Preço de reserva ótimo de Myerson

O leilão ótimo aloca somente quando a maior valoração virtual é positiva. Para valores uniformes em $[0,V]$, a valoração virtual $2v-V$ é zero em
$$r^*=\frac{V}{2}.$$
Por exemplo, com $V=200$, a reserva ótima é 100. Para uma distribuição regular, a reserva ótima não depende do número de licitantes; aumentar o número de licitantes eleva a receita esperada por meio da competição, mas mantém inalterado o limiar de reserva constante para valores uniformes. Qualquer licitante com valoração virtual abaixo de zero é excluído para evitar pagar renda de informação.

## Valoração virtual em valores acima da reserva

Quando os valores são uniformes em $[0,V]$ e a reserva ótima é $r=V/2$, um valor $v$ acima da reserva tem valoração virtual positiva
$$\phi(v)=2v-V=2(v-r).$$
Por exemplo, com $V=80$, reserva $r=40$ e valor $v=55$, a valoração virtual é $2(55)-80=30=2(55-40)$. Quanto maior o valor acima da reserva, maior o excedente virtual gerado ao alocar para esse licitante. O mecanismo ótimo maximiza o excedente virtual esperado sujeito à alocação ser monótona no valor.

## Definição

Para um licitante com distribuição de valores $F$ e densidade positiva $f$ em um suporte intervalar, a valoração virtual é
$$\phi(v)=v-\frac{1-F(v)}{f(v)}.$$
A distribuição é regular se $\phi$ é não decrescente. O leilão ótimo de Myerson para vender um objeto a licitantes com valores privados independentes maximiza a receita esperada escolhendo uma regra de alocação que maximiza o excedente virtual esperado $\sum_i \phi(v_i)q_i(v)$ sujeita à viabilidade e à monotonicidade. Quando as valorações virtuais são crescentes, o objeto vai para o licitante com a maior valoração virtual positiva, o que corresponde a um preço de reserva que resolve $\phi(r^*)=0$.

## Dedução

A receita esperada do vendedor a partir de uma regra de alocação $q_i(v)$ e de uma regra de pagamento pode ser escrita, usando integração por partes, como a esperança do excedente virtual menos termos determinados pela utilidade do tipo mais baixo de cada licitante:
$$E[\text{receita}]=E\left[\sum_i\phi(v_i)q_i(v)\right]-\sum_i U_i(v_{i,\min}).$$
Para valores uniformes em $[0,V]$, $F(v)=v/V$ e $f(v)=1/V$, logo $(1-F)/f=V-v$ e $\phi(v)=v-(V-v)=2v-V$. Maximizar pontualmente o excedente virtual esperado significa alocar para o licitante com o maior $\phi(v_i)$ positivo e reter o objeto quando todas as valorações virtuais são negativas. O ponto de corte $\phi(v)=0$ resolve $2v-V=0$, dando $v=V/2$. Em um valor $v$ acima da reserva, $\phi(v)=2v-V=2(v-V/2)$, positivo e crescente.

## Exemplo resolvido

Um vendedor enfrenta $n$ licitantes cujos valores são uniformes em $[0,120]$. A valoração virtual é $2v-120$ e a reserva ótima é $r^*=60$. Se um licitante tem valor $v=75$, sua valoração virtual é $2(75)-120=30>0$, então vender para esse licitante é lucrativo em termos virtuais; se seu valor é $v=45$, a valoração virtual é $-30$ e o mecanismo ótimo preferiria reter o objeto a vender abaixo da reserva. Com licitantes concorrentes, o objeto vai para o licitante de maior valor, desde que esse valor exceda 60.

## Contraexemplo

Para uma distribuição não regular, a valoração virtual não precisa ser crescente, e a regra simples de alocar para a maior valoração virtual positiva pode violar a monotonicidade. Por exemplo, uma distribuição com densidade bimodal pode fazer $\phi(v)$ decrescer em alguma região, de modo que o vendedor talvez precise "alisar" a valoração virtual substituindo trechos decrescentes por uma constante ou por uma curva convexificada. Então o mecanismo ótimo pode agrupar tipos e a reserva ótima pode diferir do simples ponto de cruzamento com o zero.

### Erro comum

Os estudantes às vezes igualam a reserva ótima a zero ou ao valor médio, ou aplicam a fórmula $2v-V$ a distribuições diferentes da uniforme. A reserva resolve $\phi(r)=0$ para a distribuição dada, e a valoração virtual deve ser deduzida a partir de $F$ e $f$ dessa distribuição.

## Conceitos relacionados

Esta aula se baseia no teorema da equivalência de receita. Ela fornece a base para a impossibilidade de comércio bilateral de Myerson-Satterthwaite.
