# Teste de McNemar

O teste de McNemar compara duas medições binárias emparelhadas observando apenas os pares que discordam, já que os pares que concordam não trazem informação sobre uma mudança.

## Dados binários emparelhados

Cada indivíduo é medido duas vezes, antes e depois de um tratamento, sendo cada medição sim ou não. Os dados formam uma tabela dois por dois de pares: ambos sim, sim e depois não, não e depois sim e ambos não. Com 80 indivíduos, suponha que 30 sejam sim nas duas ocasiões, 8 sejam sim e depois não, 22 sejam não e depois sim e 20 sejam não nas duas. Os 50 pares concordantes nada dizem sobre a direção da mudança.

## Pares discordantes

Apenas os 8 e os 22 são discordantes. Eles são toda a evidência. Sob a hipótese nula de nenhuma mudança, cada par discordante tem a mesma probabilidade de cair em qualquer uma das células, então os 30 pares se dividem como 30 lançamentos de uma moeda honesta. A contagem esperada em cada célula discordante é 15, enquanto um observado de 8 contra 22 está a 7 de distância dela.

## A estatística do teste

A estatística é \(\chi^2 = (b-c)^2/(b+c)\), com b e c as contagens discordantes, comparada com uma distribuição qui-quadrado com 1 grau de liberdade. Aqui \((8-22)^2/30 = 196/30\), aproximadamente 6,53, que excede o valor crítico de 3,84 ao nível de 5 por cento. Quando o total discordante é inferior a cerca de 25, a versão binomial exata é preferida, porque a aproximação pela qui-quadrado é então ruim.

O delineamento é o ponto central: o emparelhamento remove a variação entre indivíduos; o teste pergunta apenas se as discordâncias pendem para um lado.
