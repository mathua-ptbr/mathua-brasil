# Média dual

A média dual acumula gradientes em um espaço dual e retorna um ponto primal a partir da soma acumulada. É a contraparte preguiçosa do espelho descendente, que aplica cada gradiente imediatamente.

## A média acumulada

O método adiciona cada gradiente a um acumulador dual e então mapeia o acumulador de volta através da divergência. A iterada primal é, portanto, uma função de todo o histórico, e não do último passo.

## Preguiçoso versus guloso

O espelho descendente é guloso: ele se move assim que um gradiente chega. A média dual é preguiçosa: ela permanece próxima da média atual e só se move quando a evidência acumulada muda, o que produz iteradas mais suaves e regularização mais simples.

## A visão do regularizador

O acumulador pode ser lido como uma penalidade que puxa a iterada em direção à origem do espaço dual. Alterar a penalidade altera o método, e a forma proximal da penalidade recupera vários algoritmos conhecidos.

Para verificar seu entendimento, acumule gradientes no dual, compare com o espelho descendente e leia o acumulador como uma penalidade.

A média dual troca a capacidade de resposta imediata por uma média estável, e é por isso que ela se adequa a problemas em que o gradiente é ruidoso e o regularizador faz parte do objetivo.
