# Otimização AdamW

## Decaimento desacoplado

O AdamW separa o decaimento de pesos da atualização adaptativa do gradiente. O termo de decaimento encolhe os pesos diretamente, em vez de adicionar uma penalidade ao gradiente.

O desacoplamento altera a regularização efetiva. O decaimento atua sobre cada peso da mesma forma, independentemente do histórico do gradiente.

## O passo adaptativo

O passo adaptativo usa as estimativas do primeiro e do segundo momento. No caso mais simples, o passo é a taxa de aprendizado multiplicada pelo gradiente normalizado. A normalização mantém o tamanho do passo sob controle.

O passo adaptativo e o termo de decaimento são calculados separadamente e depois subtraídos do peso. Mantê-los separados é a característica que define o AdamW.

## A atualização combinada

O novo peso é o peso antigo menos o passo adaptativo menos o termo de decaimento. Uma taxa de decaimento maior ou um peso maior produz um termo de decaimento maior.

Verifique os sinais. Ambos os termos reduzem o peso na formulação usual, de modo que o novo peso é menor que o peso antigo quando o gradiente é positivo.

Uma verificação final é reescrever a resposta nas unidades e no contexto da pergunta original. Se o resultado for plausível e as unidades coincidirem, o cálculo está pronto.
