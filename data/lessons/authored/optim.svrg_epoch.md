# Snapshots e épocas

O SVRG organiza seu trabalho em épocas. Uma época é uma passagem pelos dados, e suas fronteiras decidem quando o snapshot é atualizado.

## Comprimento da época

O laço interno executa por um número fixo de passos, muitas vezes igual à quantidade de amostras. Uma época mais curta atualiza com mais frequência e reduz o viés, enquanto uma época mais longa amortiza o gradiente completo ao longo de mais passos baratos.

## O ponto do snapshot

O snapshot é tomado no iterado em que a época começa. Se o iterado se desloca muito durante a época, a correção enfraquece, e é por isso que o tamanho do passo é mantido pequeno em relação à convexidade forte.

## Custo por época

Cada época custa um gradiente completo mais um gradiente de amostra por passo interno. A passagem completa é uma fração pequena da época quando a quantidade de amostras é grande, de modo que o método permanece próximo do custo por amostra.

Para verificar seu entendimento, fixe os passos internos, tome-o no início da época e pague um gradiente completo.

Tratar o snapshot como uma fronteira de época torna explícitos a memória e a contabilização de custos, que é como o SVRG é implementado e como sua taxa de aprendizado é ajustada.
