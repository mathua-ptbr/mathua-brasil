# Reservas retrospectivas e igualdade de equivalência

A reserva retrospectiva acumula os prêmios efetivamente pagos, menos os benefícios efetivamente pagos, da emissão até a data de avaliação, e divide pelo fundo de sobreviventes. Sob o princípio da equivalência e hipóteses consistentes, ela é igual à reserva prospectiva. O ponto de vista retrospectivo é útil para a análise de excedentes, dividendos dos segurados e o custo do seguro ao longo da história de uma apólice.

## Reserva retrospectiva a partir de prêmios e benefícios passados

Na duração $t$, os prêmios líquidos passados têm valor presente na emissão $P\ddot a_{x:\overline{t}|}$ e os benefícios de morte passados têm valor presente $B A^1_{x:\overline{t}|}$. A diferença entre eles é o fundo acumulado atribuível à coorte. Dividir pelo fator de dote puro de $t$ anos ${}_t E_x=v^t{}_t p_x$ converte o valor presente na data de emissão em um valor por sobrevivente na duração $t$: ${}_tV^{\text{retro}}=(P\ddot a_{x:\overline{t}|}-B A^1_{x:\overline{t}|})/{}_t E_x$. Com $P=2.500$, anuidade antecipada passada 5, $B=100.000$, seguro temporário passado 0,03 e ${}_t E_x=0,60$, isso é $(12.500-3.000)/0,60=15.833,33$.

## Fator de dote puro de t anos

O divisor ${}_t E_x=v^t{}_t p_x$ é o valor presente de uma unidade pagável na duração $t$ condicionada à sobrevivência, também chamado de fator de dote puro. Ele desconta por $t$ anos e multiplica pela probabilidade de sobreviver da emissão até $t$. Sob sobrevivência anual constante $p$ e juros $i$, ${}_t E_x=(pv)^t$. Com $p=0,9$, $i=0,05$ e $t=5$, $pv=6/7$ e ${}_5 E_x=(6/7)^5=0,462664$. O fator está sempre entre zero e um para $p<1$ e $i>0$.

## Prêmios acumulados por sobrevivente

O valor acumulado por sobrevivente apenas dos prêmios passados é $P\ddot a_{x:\overline{t}|}(1+i)^t/{}_t p_x$, pois multiplicar o valor presente na data de emissão por $(1+i)^t$ o desloca para a duração $t$ e dividir pela probabilidade de sobrevivência o expressa por apólice sobrevivente. Com $P=2.500$, anuidade antecipada passada 5, $i=0,05$ e probabilidade de sobrevivência 0,90, os prêmios acumulados por sobrevivente são $2.500(5)(1,05)^5/0,90=12.500(1,276282)/0,90=17.726,13$. Subtrair o custo acumulado dos benefícios de morte passados por sobrevivente fornece a reserva retrospectiva; a igualdade com a reserva prospectiva vale quando o prêmio satisfaz a equivalência na emissão.

## Definição e notação

A reserva retrospectiva na duração $t$ é ${}_tV^{\text{retro}}=(\mathrm{E}[\text{VP prêmios passados}]-\mathrm{E}[\text{VP benefícios passados}])/{}_tE_x$, onde ${}_tE_x=v^t{}_t p_x$ é o fator de dote puro. Para o seguro de vida inteira com prêmio nivelado $P$, capital segurado $B$ e valor temporário passado $A^1_{x:\overline{t}|}$, isso é $(P\ddot a_{x:\overline{t}|}-B A^1_{x:\overline{t}|})/{}_tE_x$. Os prêmios acumulados por sobrevivente são $P\ddot a_{x:\overline{t}|}(1+i)^t/{}_t p_x$. A fórmula exige ${}_tE_x>0$ e uma probabilidade de sobrevivência estritamente positiva na duração $t$.

## Hipóteses e escopo

- Os prêmios e benefícios passados são avaliados usando as mesmas hipóteses de mortalidade e juros que a reserva prospectiva, para que a igualdade de equivalência valha exatamente.
- O prêmio $P$ é o prêmio líquido determinado na emissão, e os benefícios passados consistem apenas nos benefícios de morte pagos dentro dos primeiros $t$ anos.
- O fator de dote puro ${}_tE_x$ é estritamente positivo, de modo que a divisão está definida; isso exclui probabilidade de sobrevivência nula na duração $t$.
- Despesas, cancelamentos e benefícios de resgate são excluídos da reserva retrospectiva líquida, a menos que sejam explicitamente incorporados ao modelo.

## Dedução

Na emissão, o valor presente dos prêmios recebidos durante os primeiros $t$ anos é $P\sum_{k=0}^{t-1}v^k{}_k p_x=P\ddot a_{x:\overline{t}|}$. O valor presente dos benefícios de morte pagos nesses anos é $B\sum_{k=0}^{t-1}v^{k+1}{}_k p_x q_{x+k}=B A^1_{x:\overline{t}|}$. A diferença entre eles é o fundo acumulado na data de emissão. Para convertê-lo em um valor por sobrevivente no tempo $t$, acumula-se a juros até o tempo $t$ e divide-se pela probabilidade de sobrevivência: multiplica-se por $(1+i)^t/{}_t p_x=1/{}_tE_x$. Isso fornece a fórmula da reserva retrospectiva. Sob equivalência, as reservas prospectiva e retrospectiva são iguais porque ambas expressam a mesma perda esperada nula na emissão, reorganizada condicionalmente à sobrevivência até $t$.

## Exemplo resolvido

Sejam $P=2.500$, anuidade antecipada passada $\ddot a_{x:\overline{t}|}=5$, $B=100.000$, seguro temporário passado $A^1_{x:\overline{t}|}=0,03$ e fator de dote puro ${}_tE_x=0,60$. O numerador é $2.500(5)-100.000(0,03)=12.500-3.000=9.500$, então a reserva retrospectiva é $9.500/0,60=15.833,33$. Se $p=0,9$, $i=0,05$ e $t=5$, o fator de dote puro é $(6/7)^5=0,462664$. Para os prêmios acumulados por sobrevivente com $P=2.500$, anuidade antecipada 5, $i=0,05$ e ${}_5p_x=0,90$, o valor é $2.500(5)(1,05)^5/0,90=17.726,13$. Dividir a reserva pelo fator de dote puro e multiplicar pela sobrevivência e acumulação recupera o fundo líquido acumulado.

## Contraexemplo

As reservas retrospectiva e prospectiva são iguais apenas quando se usam as mesmas hipóteses e o prêmio de equivalência. Suponha que o prêmio efetivo seja $P=2.000$ em vez do prêmio líquido $2.500$ do exemplo. O numerador retrospectivo torna-se $2.000(5)-3.000=7.000$, dando $7.000/0,60=11.666,67$, enquanto uma reserva prospectiva usando fatores futuros consistentes com a equivalência pode ser maior; a diferença mede a deficiência de prêmio acumulada até a data. Outra falha é usar ${}_t p_x$ em vez de ${}_tE_x$ como divisor, o que omite a acumulação de juros $(1+i)^t$ e subestima o fundo por sobrevivente.

## Erro comum

Um erro comum é dividir apenas pela probabilidade de sobrevivência em vez de pelo fator de dote puro $v^t{}_t p_x$; este último tanto acumula juros quanto ajusta para os sobreviventes, de modo que omitir o fator de juros fornece valores na data de emissão por sobrevivente em vez de na duração $t$. Outro erro é usar o capital segurado $B$ vezes o valor do seguro completo $A_x$ em vez do valor temporário passado $A^1_{x:\overline{t}|}$ para os benefícios pagos antes de $t$; as mortes após $t$ ainda não geraram sinistros e não devem ser subtraídas em uma acumulação retrospectiva até a duração $t$.

## Conceitos relacionados

Esta aula se baseia em Valores de apólices prospectivos e reservas de prêmio líquido. Ela dá suporte a aplicações posteriores de agregação de risco e capital no domínio.
