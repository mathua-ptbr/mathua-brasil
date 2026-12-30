# A cota de Moore

**Cota de Moore:** Um grafo com grau máximo $d$ e diâmetro dois tem no máximo $d^2 + 1$ vértices.

## Grau e diâmetro

Fixe um vértice $v$. Ele contribui com um vértice a distância zero, no máximo $d$ vizinhos a distância um e no máximo $d(d-1)$ vértices a distância dois, pois cada vizinho tem no máximo $d-1$ vizinhos adicionais. Um grafo de diâmetro dois contém todos os vértices dentro desse alcance, então o total é no máximo $1 + d + d(d-1) = d^2 + 1$. O argumento se estende a qualquer diâmetro $k$ e fornece a cota de Moore para o problema grau-diâmetro.

## Resolvido: o grafo de Petersen

Com $d = 3$ a cota é $3^2 + 1 = 10$, e o grafo de Petersen a atinge: ele é 3-regular, tem diâmetro dois e possui exatamente dez vértices. O ciclo $C_5$ atinge a cota para $d = 2$, pois $2^2 + 1 = 5$. Quando a cota é atingida, todo vértice tem $d$ vizinhos e dois vizinhos de $v$ não compartilham outro vizinho, de modo que o grafo é tão eficiente quanto uma rede pode ser.

## Grafos de Moore e o problema grau-diâmetro

Um grafo de Moore atinge a cota exatamente. Os grafos de Moore conhecidos são os ciclos ímpares para $d = 2$, o grafo de Petersen para $d = 3$, o grafo de Hoffman-Singleton para $d = 7$ e o grafo completo para $d = 2$ com diâmetro um. O problema grau-diâmetro pergunta qual é o maior grafo com dado grau e diâmetro, e a cota de Moore é a primeira cota superior pela qual toda construção é medida.
