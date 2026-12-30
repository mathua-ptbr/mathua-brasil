# O expoente de um primo em um fatorial

## Potências do primo no fatorial

Um fatorial multiplica todos os números até n, e cada um deles pode conter várias cópias de um primo. O expoente desse primo no produto todo é o número total de cópias em todos os fatores.

Portanto, a questão é de contagem, e a contagem pode ser feita por potências em vez de fatorar cada número.

## Contando com partes inteiras

Os múltiplos do primo até n contribuem cada um com uma cópia, dando a parte inteira de n dividido pelo primo. Os múltiplos do seu quadrado contribuem com uma segunda cópia, os múltiplos do seu cubo com uma terceira, e assim por diante até que a potência ultrapasse n.

Somando essas partes inteiras, obtém-se o expoente, e a soma termina porque as potências acabam ultrapassando n.

## Por que cada potência é contada uma vez

Um número divisível pelo cubo do primo é contado na primeira potência, no quadrado e no cubo, o que corresponde exatamente às três cópias que ele contém. Contar por potências em vez de por números é o que torna o método curto.

Essa é a fórmula de Legendre, e é a maneira padrão de obter o expoente de um primo em um fatorial sem nenhuma fatoração.
