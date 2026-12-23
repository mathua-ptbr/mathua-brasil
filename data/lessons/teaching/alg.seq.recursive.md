# Sequências Definidas Recursivamente

## Regras Recursivas

Uma sequência definida recursivamente fornece um ou mais valores iniciais e uma regra que produz cada termo seguinte a partir dos anteriores. Por exemplo, a1 = 3 e a(n+1) = a(n) + 4 definem uma sequência aritmética por adição repetida. A regra não é uma fórmula para o n-ésimo termo diretamente; é um procedimento, e gerar termos significa aplicá-lo em ordem. Escrever os primeiros termos é a maneira mais rápida de ver o padrão.

## Recursão Aritmética e Geométrica

Quando cada termo é o termo anterior mais uma constante, a sequência é aritmética e a constante é a razão comum. Quando cada termo é o termo anterior multiplicado por uma constante, a sequência é geométrica e a constante é a razão comum. A recursão também pode combinar termos, como na regra de Fibonacci a(n+2) = a(n+1) + a(n), que não é nem aritmética nem geométrica. Reconhecer o tipo indica qual forma fechada procurar.

## Formas Fechadas

Uma forma fechada expressa a(n) diretamente em termos de n. Para a recursão aritmética, é a1 + (n - 1)d, e para a recursão geométrica, é a1 r^(n-1). Substituir n fornece um termo posterior sem listar todos os anteriores, que é a principal razão para converter. Para outras recorrências, calcular vários termos e conjecturar um padrão é um começo razoável, mas a conjectura deve ser verificada contra a regra antes de ser usada.
