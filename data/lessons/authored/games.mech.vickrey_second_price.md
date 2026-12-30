# Leilão de Vickrey de segundo preço e leilão inglês ascendente

Em um leilão de segundo preço com lances selados, o maior licitante vence, mas paga o segundo maior lance. Dar um lance igual ao valor verdadeiro é uma estratégia fracamente dominante, o que torna o mecanismo simples e eficiente sob valores privados. O leilão inglês ascendente é estrategicamente equivalente ao leilão de segundo preço, pois o preço sobe até que reste apenas o licitante de maior valor.

## Determinação do vencedor e pagamento de segundo preço

Em um leilão de segundo preço, o vencedor é o licitante com o maior lance, mas o preço pago é igual ao segundo maior lance. Se o maior lance é $h$ e o segundo maior é $s$, o vencedor paga
$$p=s.$$
Por exemplo, com lances 140, 110 e 75, o maior licitante vence e paga 110, não 140. O excedente do vencedor é $h-s$ quando o valor do vencedor é igual ao seu lance, e a receita do vendedor é $s$. O maior lance influencia quem vence, mas não quanto é pago.

## Lances verdadeiros e excedente do licitante

Se um licitante atribui ao item o valor $v$ e o maior lance concorrente dos rivais é $r$, dar um lance verdadeiro vence exatamente quando $v>r$ e, nesse caso, paga $r$, gerando excedente
$$\max(0,v-r).$$
Por exemplo, com valor 90 e lance rival 65, o licitante vence e ganha $90-65=25$; com valor 50 e lance rival 65, o licitante perde e ganha 0. Dar um lance verdadeiro é fracamente dominante porque dar um lance acima do valor não pode melhorar o preço ao vencer e pode causar prejuízo ao pagar a mais, enquanto dar um lance abaixo do valor só pode fazer perder vitórias lucrativas.

## Mecânica do leilão inglês ascendente

Em um leilão inglês ascendente, o leiloeiro eleva o lance vigente em um incremento até que nenhum licitante esteja disposto a continuar. Se o lance vigente é $r$ e o incremento exigido é $d$, o próximo lance permitido é
$$r+d.$$
Por exemplo, com lance vigente 200 e incremento 10, o próximo lance é 210. Um licitante com valor $v$ está disposto a dar esse lance apenas se $r+d\le v$; caso contrário, o licitante desiste. O leilão termina quando resta apenas um licitante, e o preço final se aproxima do segundo maior valor, assim como em um leilão de Vickrey com lances selados.

## Definição

Um leilão de segundo preço com lances selados tem $n\ge2$ licitantes que enviam simultaneamente lances não negativos $b_i$. O licitante com o maior lance vence o objeto e paga o segundo maior lance; todos os outros não pagam nada. Em um leilão inglês ascendente, o preço sobe por meio de lances anunciados até que reste apenas um licitante. No modelo de valores privados independentes, cada licitante conhece seu próprio valor $v_i$ e os valores são extraídos independentemente de uma distribuição comum. Uma estratégia é fracamente dominante se dar um lance verdadeiro maximiza o pagamento esperado contra todo perfil de lances dos rivais.

## Dedução

Fixe os lances dos outros licitantes e seja $r$ o máximo deles. Se um licitante dá um lance $b$, ele vence quando $b>r$ e paga $r$, obtendo utilidade $v-r$ se $b>r$ e 0 caso contrário. Se $v>r$, qualquer lance acima de $r$ gera $v-r>0$, enquanto dar um lance abaixo de $r$ gera 0, então dar um lance verdadeiro $b=v$ é ótimo. Se $v<r$, qualquer lance acima de $r$ venceria e geraria $v-r<0$, enquanto dar um lance abaixo de $r$ gera 0, então dar um lance abaixo de $r$ é ótimo e $b=v$ obtém zero. Assim, dar o lance $v$ é fracamente dominante independentemente da distribuição dos lances dos rivais, e o excedente esperado condicional a $r$ é $\max(0,v-r)$.

## Exemplo resolvido

Três licitantes têm valores 120, 95 e 60 e dão lances verdadeiros. O maior lance é 120 e o segundo maior é 95. O primeiro licitante vence e paga 95, ganhando excedente $120-95=25$. O vendedor arrecada 95. Suponha, em vez disso, que um licitante tenha valor 80 e enfrente um maior lance rival de 80. Dar um lance verdadeiro gera um empate com excedente zero sob qualquer regra de desempate e nenhum ganho positivo; dar um lance maior arrisca excedente negativo e dar um lance menor não abre mão de nenhuma negociação lucrativa. Na versão inglesa, com lance vigente 90 e incremento 5, um licitante com valor 100 sobe para 95, enquanto um licitante com valor 90 desiste.

## Contraexemplo

Dar um lance verdadeiro não é uma estratégia estritamente dominante porque podem ocorrer empates. Se um licitante enfrenta um lance rival igual ao seu valor, dar exatamente o valor e dar um lance menor geram ambos excedente zero, então não há vantagem estrita. Além disso, o leilão é eficiente apenas sob valores privados e sem sinergias entre licitantes; com valores comuns ou restrições orçamentárias, o argumento simples de estratégia dominante pode falhar.

### Erro comum

Os estudantes às vezes dizem que o vencedor paga seu próprio lance ou calculam o excedente como valor menos o lance vencedor, em vez de valor menos o segundo maior lance. Em um leilão de segundo preço, o vencedor paga o maior lance concorrente, e o próprio lance do licitante determina apenas se ele vence.

## Conceitos relacionados

Esta aula se baseia em Mecanismos diretos e no princípio da revelação. Ela fornece a base para leilões de primeiro preço com lances selados e leilões holandeses e para os mecanismos de Vickrey-Clarke-Groves.
