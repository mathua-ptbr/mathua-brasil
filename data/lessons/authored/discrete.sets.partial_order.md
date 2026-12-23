# Ordens parciais e comparabilidade

Uma **ordem parcial** é uma relação reflexiva, antissimétrica e transitiva. A divisibilidade nos inteiros positivos é o exemplo padrão: \(a \mid a\), \(a \mid b\) e \(b \mid a\) forçam \(a = b\), e \(a \mid b\) com \(b \mid c\) dá \(a \mid c\).

## Ordens parciais

"Parcial" é o ponto central do nome: dois elementos não precisam ser comparáveis. Nos inteiros positivos, 2 e 3 não dividem um ao outro, então a ordem os deixa lado a lado. Uma **ordem total** é o caso especial em que todo par é comparável, e o \(\le\) usual nos inteiros é uma delas.

O diagrama de Hasse desenha uma ordem parcial sem as arestas que a transitividade força: os elementos são posicionados por nível, e uma linha liga \(a\) e \(b\) quando \(a \prec b\) e nada fica entre eles. Lendo de baixo para cima, recupera-se a relação.

## Comparabilidade

Dois elementos são **comparáveis** quando um está abaixo do outro. Contar pares comparáveis é uma forma de medir o quão longe uma ordem está de ser total: uma ordem total em \(n\) elementos tem \(\binom{n}{2}\) pares comparáveis, e uma ordem parcial tem menos.

Para a divisibilidade em \(\{1,2,3,4,6,12\}\), os pares comparáveis com desigualdade estrita são \(1 \mid 2, 1 \mid 3, 1 \mid 4, 1 \mid 6, 1 \mid 12\), depois \(2 \mid 4, 2 \mid 6, 2 \mid 12\), depois \(3 \mid 6, 3 \mid 12\), depois \(4 \mid 12\) e \(6 \mid 12\): doze no total, contra os quinze pares que uma ordem total daria.

## Contagem de pares comparáveis

Enumerar os pares é o método confiável para uma ordem pequena: liste os elementos em ordem crescente e, para cada um, conte seus múltiplos que também estão no conjunto. O total conta cada par comparável uma vez, porque o elemento menor é o que está sendo enumerado.

A comparação com \(\binom{n}{2}\) é uma verificação, não um atalho: a igualdade significa que a ordem é total, e um déficit mede os pares incomparáveis. Para o conjunto de divisores acima, os três pares que faltam são exatamente os incomparáveis.
