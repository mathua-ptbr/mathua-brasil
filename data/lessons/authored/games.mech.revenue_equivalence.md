# Teorema da equivalência de receita

O teorema da equivalência de receita diz que, em um cenário simétrico de valores privados independentes, quaisquer dois mecanismos de leilão que alocam de forma eficiente e atribuem utilidade esperada nula ao tipo mais baixo produzem a mesma receita esperada. Leilões de primeiro preço e de segundo preço, portanto, geram a mesma receita para o vendedor, ainda que as regras de pagamento sejam diferentes. O teorema relaciona as regras de alocação aos pagamentos esperados por meio da renda informacional de cada licitante.

## Receita esperada com valores uniformes

Para $n$ licitantes com valores independentes uniformes em $[0,V]$ e alocação eficiente, a receita esperada é
$$E[R]=\frac{n-1}{n+1}V.$$
Por exemplo, com $n=4$ licitantes e $V=1000$, a receita esperada é $(3/5)(1000)=600$. Tanto um leilão de primeiro preço quanto um de segundo preço geram essa receita esperada sob comportamento de equilíbrio simétrico. À medida que $n$ cresce, a fração $(n-1)/(n+1)$ se aproxima de um, de modo que a competição leva a receita em direção ao valor máximo.

## Utilidade esperada do licitante e pagamentos

Em qualquer leilão simétrico eficiente com valor de participação nulo no tipo mais baixo, um licitante com valor $v$ que vence com probabilidade $\Pi(v)$ e tem pagamento esperado $M(v)$ recebe utilidade esperada
$$u(v)=\Pi(v)v-M(v).$$
Por exemplo, se um licitante vence com probabilidade de 60 por cento, tem valor 200 e pagamento esperado 80, a utilidade esperada é $0,6(200)-80=40$. A equivalência de receita determina $M(v)$ uma vez fixada a regra de alocação $\Pi(v)$, de modo que diferentes esquemas de pagamento que implementam a mesma alocação produzem os mesmos pagamentos esperados.

## Preços de reserva e receita do vendedor

Um preço de reserva $r$ significa que o vendedor não venderá abaixo de $r$. Em um leilão de segundo preço com reserva $r$, maior lance $h$ e segundo maior lance $s$, a venda ocorre somente se $h\ge r$, e o preço pago é
$$p=\max(r,s).$$
Por exemplo, com reserva 150, maior lance 300 e segundo maior lance 120, o vencedor paga 150 em vez de 120. Se o segundo maior lance superasse a reserva, digamos 180, o preço seria 180. Uma reserva pode aumentar a receita quando o segundo maior valor é baixo, mas corre o risco de não haver venda quando todos os lances ficam abaixo dela.

## Definição

Considere um leilão simétrico de valores privados independentes com $n$ licitantes, valores sorteados i.i.d. de uma distribuição $F$ com densidade positiva em um intervalo, e licitantes e vendedor neutros ao risco. Uma regra de alocação atribui o objeto a um licitante com o maior valor (alocação eficiente). Um mecanismo direto é compatível com incentivos e individualmente racional se cada tipo reporta a verdade e recebe utilidade esperada não negativa. O teorema da equivalência de receita afirma que quaisquer dois desses mecanismos com a mesma regra de alocação e a mesma utilidade esperada para o tipo mais baixo produzem o mesmo pagamento esperado para cada tipo e, portanto, a mesma receita esperada para o vendedor.

## Dedução

Seja $U(v)$ a utilidade esperada de equilíbrio de um licitante com valor $v$ e seja $Q(v)$ a probabilidade de vitória. A compatibilidade com incentivos implica a condição do envelope $U'(v)=Q(v)$ quase em toda parte, pois um pequeno aumento no valor não altera o relato ótimo em primeira ordem. Integrando a partir do tipo mais baixo $v_0$, obtém-se $U(v)=U(v_0)+\int_{v_0}^v Q(t)\,dt$. Como a utilidade esperada é igual a $vQ(v)-M(v)$ para o pagamento $M(v)$, o pagamento esperado é $M(v)=vQ(v)-U(v)$. Assim, o cronograma de pagamentos é determinado inteiramente pela regra de alocação e pela utilidade de fronteira $U(v_0)$. Para valores uniformes em $[0,V]$ com alocação eficiente, o maior valor tem distribuição com esperança $V(n-1)/(n+1)$, e o pagamento esperado do vencedor é igual a essa estatística de ordem esperada, resultando na receita do vendedor $V(n-1)/(n+1)$.

## Exemplo resolvido

Suponha que $n=3$ licitantes tenham valores independentes uniformes em $[0,1]$ e que o vendedor use um leilão eficiente sem reserva. A equivalência de receita prevê receita esperada
$$\frac{3-1}{3+1}\cdot1=\frac12.$$
Em um leilão de segundo preço, o vendedor recebe o segundo maior de três sorteios uniformes, cuja esperança é $1/2$. Em um leilão simétrico de primeiro preço, cada licitante usa a função de lance $b(v)=2v/3$, e o mesmo pagamento esperado $1/2$ resulta. Se o vendedor fixa uma reserva de 0,4, o preço pago é o máximo entre a reserva e o segundo maior lance, o que altera o cálculo da receita porque a alocação deixa de ser a mesma em todos os estados.

## Contraexemplo

A equivalência de receita falha quando a regra de alocação difere ou quando o tipo mais baixo recebe utilidade esperada diferente. Suponha que o vendedor fixe um preço de reserva que às vezes deixa o objeto sem venda mesmo quando os licitantes têm valores positivos. A regra de alocação deixa de ser eficiente em todos os estados, de modo que a receita esperada pode mudar e não é determinada pela fórmula sem reserva. De modo semelhante, se os licitantes são avessos ao risco ou se os valores são correlacionados, as hipóteses de simetria e de valores privados falham, e diferentes formatos de leilão podem produzir receitas diferentes.

### Erro comum

Os estudantes às vezes pensam que a equivalência de receita diz que leilões de primeiro preço e de segundo preço têm funções de lance idênticas ou pagamentos idênticos em cada realização. Ela diz que a receita esperada e os pagamentos esperados, dada a alocação, são iguais, enquanto os pagamentos efetivos diferem: os vencedores do primeiro preço pagam seus próprios lances e os vencedores do segundo preço pagam o segundo maior lance.

## Conceitos relacionados

Esta aula se baseia em Leilão de primeiro preço selado e Leilão holandês. Ela fornece a base para Valorações virtuais e leilões ótimos de Myerson.
