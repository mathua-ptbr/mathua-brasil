# Diferenças divididas de Newton

**Diferenças divididas:** as inclinações sucessivas que constroem a forma de Newton do interpolador, que pode ser estendida a um novo nó sem reconstruir os termos anteriores.

## Inclinações sucessivas

A primeira diferença dividida de dois pontos é a inclinação entre eles. Diferenças divididas de ordem superior dividem a diferença de duas de ordem inferior pela distância entre os nós externos. Elas generalizam a ideia de derivada para dados que estão espalhados, e a diferença dividida principal é o coeficiente principal do interpolador.

## Exemplo resolvido: uma primeira diferença

Para os pontos um, dois e quatro, onze, a primeira diferença dividida é onze menos dois dividido por quatro menos um, que é três. Essa inclinação é o coeficiente da primeira potência na forma de Newton do interpolador. Pontos adicionais acrescentam novos termos sem alterar os que já foram calculados.

## A forma de Newton

O interpolador é o primeiro valor mais a primeira diferença vezes a primeira distância mais a segunda diferença vezes duas distâncias, e assim por diante. Como cada termo envolve apenas o novo nó, um novo ponto acrescenta um termo e deixa o restante intacto. Essa é a vantagem prática das diferenças divididas em relação à construção de Lagrange.
