# O regulador linear quadrático

O regulador linear quadrático é o problema de controle ótimo com dinâmica linear e custo quadrático. É o único problema de controle ótimo com solução em forma fechada, e essa solução é uma lei de realimentação de estados.

## O problema

O estado evolui sob um mapa linear mais uma entrada de controle linear. O custo penaliza o desvio do estado e o esforço de controle com pesos semidefinido positivo e definido positivo, e o horizonte é frequentemente infinito.

## A lei de realimentação

O controle ótimo é uma matriz constante multiplicada pelo estado, de modo que o controle é calculado a partir do estado atual, e não de uma trajetória pré-calculada. A matriz vem da solução de uma equação algébrica de Riccati.

## Os pesos como projeto

O peso do estado e o peso do controle equilibram a velocidade de acomodação contra o esforço. Alterá-los muda os polos de malha fechada, de modo que ajustar o regulador é um exercício de alocação de polos expresso em termos de custo.

Para verificar seu entendimento, use dinâmica linear, multiplique o estado por uma matriz e equilibre velocidade contra esforço.

O regulador é o caso de referência para o controle ótimo: uma lei de realimentação em forma fechada cuja única liberdade de projeto é o par de pesos.
