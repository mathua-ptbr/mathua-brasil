# Erro Absoluto Médio

**Erro absoluto médio:** Para os resíduos $r_i = y_i - \hat{y}_i$, o erro absoluto médio é $(1/n)\sum |r_i|$. É o tamanho médio do erro, nas unidades da variável-alvo, sem um quadrado para amplificar erros grandes.

## O resíduo absoluto médio

O valor absoluto torna todo resíduo positivo, de modo que erros em direções opostas não podem se cancelar. A média mantém o resultado na escala dos dados: um EAM de 3 significa que as previsões tipicamente estão a 3 unidades de distância, independentemente de os erros estarem acima ou abaixo.

## Resolvido: EAM de quatro resíduos

1. Resíduos 1, -2, 3 e 0.
2. Os valores absolutos 1, 2, 3 e 0 somam 6.
3. Divida por 4: EAM = 1,5.

## Quando o EAM supera o EQM

Elevar ao quadrado dá a um valor atípico um peso proporcional ao quadrado de seu tamanho, de modo que um único ponto ruim pode dominar o ajuste. A perda absoluta cresce linearmente e, portanto, é robusta a valores atípicos, razão pela qual a aula de mínimos quadrados a menciona. O custo é que o valor absoluto não é diferenciável em zero, então o minimizador é encontrado por programação linear ou métodos de subgradiente, em vez de uma forma fechada.
