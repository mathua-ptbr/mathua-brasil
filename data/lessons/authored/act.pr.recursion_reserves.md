# Relações recursivas de reservas e importância segurada líquida em risco

As recursões de reservas ligam anos de apólice consecutivos por meio de uma identidade contábil de sobrevivência-morte de um ano. Partindo da reserva atual e do prêmio, o fundo rende juros e deve cobrir o capital segurado dos que morrem e a próxima reserva dos que sobrevivem. A recursão é a base dos modelos de participação em ativos, do teste de lucro e das equações de Thiele contínuas, e conecta a importância segurada líquida em risco à reserva.

## Recursão prospectiva da reserva para o próximo ano

A recursão prospectiva da reserva de prêmio puro é $({}_tV+P)(1+i)=q_{x+t}B+p_{x+t}{}_{t+1}V$, em que ${}_tV$ é a reserva na duração $t$ antes do pagamento do prêmio, $P$ é o prêmio puro anual, $q_{x+t}$ é a probabilidade de morte em um ano, $p_{x+t}=1-q_{x+t}$ e $B$ é o capital segurado. Resolvendo para a próxima reserva, obtém-se ${}_{t+1}V=(({}_tV+P)(1+i)-q_{x+t}B)/p_{x+t}$. Com ${}_tV=1.000$, $P=500$, $i=0,05$, $q=0,01$ e $B=50.000$, o fundo após os juros é $1.500(1,05)=1.575$, os sinistros por morte consomem $0,01(50.000)=500$ e, dividindo os $1.075$ restantes por $0,99$, obtém-se ${}_{t+1}V=1.085,86$.

## Recursão retrospectiva da reserva para o ano anterior

Reorganizando a mesma recursão, obtém-se a reserva anterior a partir da próxima reserva: ${}_tV=(q_{x+t}B+p_{x+t}{}_{t+1}V)/(1+i)-P$. Essa forma retrospectiva mostra que o fundo anterior deve ser igual à obrigação esperada ao fim do ano, descontada, menos o prêmio pago na duração $t$. Com ${}_{t+1}V=1.200$, $P=500$, $i=0,05$, $q=0,02$ e $B=50.000$, a obrigação esperada ao fim do ano é $0,02(50.000)+0,98(1.200)=1.000+1.176=2.176$, que descontada resulta em $2.176/1,05=2.072,38$; subtraindo o prêmio, obtém-se ${}_tV=1.572,38$.

## Encargo de mortalidade sobre a importância segurada líquida em risco

A importância segurada líquida em risco ao fim do ano é $B-{}_{t+1}V$, o valor adicional que a seguradora deve pagar em caso de morte além da reserva já constituída. O valor presente do encargo de mortalidade esperado para o ano seguinte é $(1+i)^{-1}q_{x+t}(B-{}_{t+1}V)$. Com $B=100.000$, ${}_{t+1}V=5.000$, $q=0,02$ e $i=0,05$, a importância segurada líquida em risco é $95.000$ e o valor presente do encargo de mortalidade é $0,02(95.000)/1,05=1.809,52$. A recursão pode ser reescrita como $({}_tV+P)=v[{}_{t+1}V+q_{x+t}(B-{}_{t+1}V)]$, mostrando que a reserva mais o prêmio financiam a reserva de sobrevivência mais o encargo de mortalidade descontado.

## Definição e notação

Para uma apólice com reserva ${}_tV$ na duração $t$, prêmio puro anual $P$, probabilidade de morte em um ano $q_{x+t}$, probabilidade de sobrevivência $p_{x+t}=1-q_{x+t}$ e capital segurado $B$, a recursão da reserva de prêmio puro é $({}_tV+P)(1+i)=q_{x+t}B+p_{x+t}{}_{t+1}V$. Formas equivalentes são ${}_{t+1}V=(({}_tV+P)(1+i)-q_{x+t}B)/p_{x+t}$ e ${}_tV=(q_{x+t}B+p_{x+t}{}_{t+1}V)/(1+i)-P$. A importância segurada líquida em risco na duração $t+1$ é $B-{}_{t+1}V$, e o valor presente do encargo de mortalidade esperado é $q_{x+t}(B-{}_{t+1}V)/(1+i)$. A fórmula prospectiva exige $p_{x+t}>0$.

## Hipóteses e escopo

- O prêmio $P$ é pago no início do ano de apólice e o capital segurado $B$ é pago ao fim do ano se a morte ocorrer durante ele.
- Os juros são creditados à taxa efetiva constante $i$ ao longo do ano, e a mortalidade durante o ano segue a probabilidade $q_{x+t}$.
- As reservas são reservas de prêmio puro, sem despesas, cancelamentos ou benefícios de resgate, a menos que estes sejam explicitamente adicionados à recursão.
- A probabilidade de sobrevivência $p_{x+t}=1-q_{x+t}$ deve ser positiva para a recursão prospectiva, e ${}_0V=0$ sob equivalência na emissão para uma apólice de prêmio puro.

## Dedução

No início do ano, a seguradora detém ${}_tV$ e recebe o prêmio $P$. Investido à taxa $i$, o fundo torna-se $({}_tV+P)(1+i)$ ao fim do ano, antes dos sinistros. Com probabilidade $q_{x+t}$, o segurado morre e a seguradora paga $B$; com probabilidade $p_{x+t}$, o segurado sobrevive e a seguradora deve constituir ${}_{t+1}V$ para garantir obrigações futuras. A exigência esperada ao fim do ano é $q_{x+t}B+p_{x+t}{}_{t+1}V$. Igualando o fundo disponível a essa exigência esperada, obtém-se a recursão. O rearranjo fornece imediatamente as formas prospectiva, retrospectiva e de encargo de mortalidade; a forma de encargo de mortalidade escreve $qB+pV_{\text{next}}=V_{\text{next}}+q(B-V_{\text{next}})$ e desconta por $v$.

## Exemplo resolvido

Tome ${}_tV=1.000$, $P=500$, $i=0,05$, $q=0,01$ e $B=50.000$. O fundo disponível ao fim do ano é $(1.000+500)(1,05)=1.575$. A contribuição do sinistro por morte é $0,01(50.000)=500$, restando $1.075$ para financiar os sobreviventes. Dividindo por $p=0,99$, obtém-se ${}_{t+1}V=1.085,86$. Revertendo a partir de ${}_{t+1}V=1.200$ com $P=500$, $q=0,02$ e $B=50.000$, a obrigação esperada ao fim do ano é $0,02(50.000)+0,98(1.200)=2.176$; descontada para $2.072,38$ e reduzida pelo prêmio de 500, obtém-se ${}_tV=1.572,38$. Para $B=100.000$, ${}_{t+1}V=5.000$, $q=0,02$ e $i=0,05$, a importância segurada líquida em risco é $95.000$ e o valor presente do encargo de mortalidade é $0,02(95.000)/1,05=1.809,52$.

## Contraexemplo

Se $p_{x+t}=0$, a recursão prospectiva divide por zero e não existe próxima reserva, pois ninguém sobrevive até a próxima duração. Outro uso inválido é tratar ${}_{t+1}V$ como a própria importância segurada líquida em risco; a importância segurada líquida em risco é $B-{}_{t+1}V$, que é igual a $B$ apenas quando a reserva é zero. Se as reservas excederem o capital segurado, a importância segurada líquida em risco torna-se negativa, o que pode ocorrer em alguns contratos do tipo poupança; nesse caso, o encargo de mortalidade é negativo e a recursão ainda se equilibra algebricamente, mas a interpretação como um valor positivo de seguro em risco deixa de valer.

## Erro comum

Um erro comum é descontar o capital segurado e a reserva de sobrevivência ao mesmo tempo em que se creditam juros, ou omitir os juros sobre o prêmio recebido no início do ano. O fundo disponível ao fim do ano é $({}_tV+P)(1+i)$, e não ${}_tV+P+qB$ ou $({}_tV+P)+i{}_tV$. Outro erro frequente é usar $B$ em vez de $B-{}_{t+1}V$ na forma de encargo de mortalidade, o que contabiliza todo o capital segurado como risco adicional, ainda que a reserva já garanta parte dele.

## Conceitos relacionados

Esta aula baseia-se em Valores prospectivos de apólices e reservas de prêmio puro. Ela fornece a base para a equação diferencial de Thiele para reservas contínuas, o teorema de Hattendorff e a ortogonalidade das perdas anuais e o teste de lucro por fluxo de caixa e participação em ativos.
