# Penalidades de gradiente

Uma penalidade de gradiente adiciona a norma de um gradiente ao objetivo. A penalidade desencoraja uma resposta íngreme ou instável e pode impor uma restrição sobre a derivada sem uma projeção rígida.

## Os dois usos

Em modelos generativos, a penalidade mantém o discriminador suave para que seu gradiente carregue sinal. Em otimização com restrições, a penalidade é uma forma suave de impor uma condição de Lipschitz sobre um mapa aprendido.

## A discretização

A norma do gradiente é calculada em pontos amostrados, muitas vezes interpolados entre dados reais e gerados. A penalidade é, portanto, uma estimativa de Monte Carlo e tem sua própria variância.

## O peso

O peso da penalidade equilibra a satisfação da restrição contra o objetivo original. Um peso muito pequeno deixa a restrição violada, e um peso muito grande achata o modelo.

Para verificar seu entendimento, suavize um discriminador, amostre pontos e equilibre a restrição contra o objetivo.

Uma penalidade de gradiente é uma restrição de Lipschitz suave, e seu peso é a única alavanca entre fidelidade e suavidade.
