# Otimização RMSProp

## A média decaída

O RMSProp mantém uma média decaída dos gradientes ao quadrado. A média dá mais peso aos gradientes recentes e menos aos antigos. A taxa de decaimento controla a rapidez com que a memória se desvanece.

A raiz quadrada da média escala o gradiente. Uma média grande produz uma atualização menor, o que estabiliza o treinamento.

## A atualização

A atualização é a taxa de aprendizado multiplicada pelo gradiente dividido pela raiz quadrada da média decaída. O parâmetro se move em sentido oposto ao gradiente.

Uma pequena constante costuma ser adicionada dentro da raiz quadrada para evitar divisão por zero. A estrutura da atualização é a mesma com ou sem ela.

## Comparando com o AdaGrad

O AdaGrad acumula todos os gradientes ao quadrado, então seu denominador cresce sem limite. O RMSProp esquece os gradientes antigos, então seu denominador pode diminuir e suas atualizações podem continuar úteis.

A taxa de decaimento é a principal diferença. Um decaimento próximo de um lembra por mais tempo, enquanto um decaimento menor reage mais rápido aos gradientes recentes.

Uma verificação final é reafirmar a resposta nas unidades e no contexto da pergunta original. Se o resultado for plausível e as unidades coincidirem, o cálculo está pronto.
