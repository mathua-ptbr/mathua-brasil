# Leilões de primeiro preço com lances selados e leilões holandeses

Em um leilão de primeiro preço com lances selados, o maior licitante vence e paga o próprio lance, de modo que os licitantes precisam dar lances abaixo de seus valores para obter excedente. O leilão holandês é estrategicamente equivalente ao formato de primeiro preço com lances selados, porque o primeiro licitante a aceitar o preço decrescente se compromete a pagar exatamente esse preço. Sob valores privados independentes simétricos com distribuições uniformes, os lances de equilíbrio têm uma forma fechada simples.

## Lance abaixo do valor com valores uniformes

Com $n$ licitantes neutros ao risco cujos valores são independentes e uniformes em um intervalo $[0,M]$, o lance de equilíbrio simétrico para um licitante com valor $v$ é
$$b(v)=\frac{n-1}{n}v.$$
Por exemplo, com $n=4$ licitantes, valor $v=800$ e $M=1000$, o lance de equilíbrio é $(3/4)(800)=600$. O lance aumenta com o valor e com o número de licitantes; à medida que a competição aumenta, o lance se aproxima do valor verdadeiro. Com menos licitantes, cada um dá um lance mais agressivo abaixo do valor para reter excedente.

## Excedente do vencedor em um leilão de primeiro preço

Em um leilão de primeiro preço, o vencedor paga o próprio lance $b$ e avalia o objeto em $v$, de modo que o excedente é
$$v-b.$$
Por exemplo, um licitante com valor 250 que dá um lance de 190 vence e ganha 60; se tivesse dado um lance de 250 e vencido, o excedente seria zero. Dar um lance menor aumenta o excedente condicionado à vitória, mas reduz a probabilidade de vencer. O lance de equilíbrio equilibra esses dois efeitos, de modo que o pagamento esperado é maximizado no equilíbrio simétrico.

## Trajetória de preço do leilão holandês

Um leilão holandês começa em um preço anunciado alto $P$ e diminui o preço continuamente ou em passos discretos. Se o preço cai $d$ por segundo, então após $t$ segundos o preço do relógio é
$$P-dt.$$
Por exemplo, um relógio que começa em 500 e cai 15 por segundo mostra $500-15(8)=380$ após 8 segundos. Um licitante decide quanto tempo esperar antes de reivindicar o objeto; o preço de parada é o pagamento efetivo. Estrategicamente, a decisão de quando parar é equivalente a escolher um lance em um leilão de primeiro preço com lances selados.

## Definição

Um leilão de primeiro preço com lances selados tem $n$ licitantes enviando lances simultaneamente; o maior licitante vence e paga o próprio lance. Um leilão holandês começa em um preço $P$ e diminui ao longo do tempo até que algum licitante opte por comprar ao preço corrente. No modelo de valores privados independentes simétricos, os valores $V_i$ são amostras i.i.d. de uma distribuição contínua $F$ em $[0,M]$ com densidade $f$, e uma função de lance de equilíbrio simétrico $b(v)$ satisfaz a condição de primeira ordem para maximizar $(v-b)\Pr(\text{vencer}\mid b)$.

## Dedução

Suponha que todos os rivais usem a mesma função de lance crescente $b$. Se um licitante com valor $v$ dá um lance $b$, ele vence quando todos os rivais têm valores abaixo de $b^{-1}(b)$, o que ocorre com probabilidade $F(b^{-1}(b))^{n-1}$. O pagamento esperado é $(v-b)F(b^{-1}(b))^{n-1}$. Em um equilíbrio simétrico $b=b(v)$, de modo que $b^{-1}(b(v))=v$. Tomando a derivada em relação ao lance e igualando-a a zero, obtém-se a equação diferencial $b'(v)F(v)^{n-1}=(v-b(v))(n-1)f(v)F(v)^{n-2}$. Com $F(v)=v/M$ uniforme e $f=1/M$, a solução com condição de contorno $b(0)=0$ é $b(v)=(n-1)v/n$. O leilão holandês produz a mesma regra de parada, porque esperar para aceitar ao preço $b$ é equivalente a se comprometer a dar um lance $b$ no formato com lances selados.

## Exemplo resolvido

Cinco licitantes têm valores independentes uniformes em $[0,1000]$ e um licitante tem valor 700. O lance de equilíbrio simétrico é $(5-1)/5\cdot700=560$. Se o licitante vence a 560, seu excedente é $700-560=140$. Em um leilão holandês com relógio começando em 1000 e caindo 20 por segundo, o licitante planeja aceitar quando o relógio atingir 560, o que ocorre após $(1000-560)/20=22$ segundos. Se o relógio atingir 620 após 19 segundos, o licitante espera em vez de aceitar, porque $620>560$.

## Contraexemplo

A fórmula linear de lance abaixo do valor não se aplica a distribuições de valores ou atitudes de risco arbitrárias. Com uma distribuição de valores enviesada para avaliações altas, o lance de equilíbrio não é uma fração constante do valor, e com licitantes avessos ao risco os lances de equilíbrio podem ser maiores do que os lances neutros ao risco, porque vencer é valorizado com mais força. Além disso, com licitantes assimétricos não há uma única função de lance simétrica, e o leilão holandês é estrategicamente equivalente ao de primeiro preço com lances selados apenas sob as mesmas hipóteses de informação e compromisso.

### Erro comum

Os estudantes às vezes usam a regra de pagamento de segundo preço em um leilão de primeiro preço ou subtraem o lance do segundo maior valor. Em um leilão de primeiro preço, o vencedor paga o próprio lance, de modo que os lances de equilíbrio devem ser calculados levando em conta a probabilidade de vencer, em vez de dar um lance verdadeiro.

## Conceitos relacionados

Esta aula se baseia em Leilão de Vickrey de segundo preço e leilão inglês ascendente. Ela fornece a base para o teorema da equivalência de receita.
