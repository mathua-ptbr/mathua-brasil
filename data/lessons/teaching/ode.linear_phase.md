# Sistemas Lineares e Retratos de Fase

**Sistema linear:** $x' = Ax$ com $A$ uma matriz 2 por 2 constante. Os autovalores de $A$ classificam o equilíbrio na origem: leia-os, e todo o retrato de fase decorre disso.

## Resolvido: uma sela a partir de diag(2, -3)

Tome $A$ com autovalores 2 e $-3$:
1. Sinais opostos: uma direção cresce, outra encolhe, sela.
2. Ao longo da direção $-3$ as trajetórias se aproximam da origem; ao longo da direção 2 elas se afastam.
3. Partidas fora dos eixos percorrem curvas hiperbólicas que se aproximam do eixo que encolhe na chegada e se abrem ao longo do eixo que cresce na saída.

Logo, uma sela é instável: quase toda partida acaba saindo ao longo da direção que cresce.

## Resolvido: um nó e uma espiral

Tome os autovalores $-1, -2$:
1. Ambos reais e negativos: toda direção encolhe, um nó estável, todas as trajetórias afundam em direção à origem.
2. Agora tome $0.5 \pm 2i$: a parte imaginária significa rotação, a parte real positiva 0,5 significa crescimento.
3. Então esse par é uma espiral instável, círculos que se enrolam para fora.

Logo, a receita é: par real, verifique os sinais (nó versus sela); par complexo, verifique a parte real (espiral para dentro, para fora, ou centro quando ela é zero).

## Os autovalores decidem o retrato de fase

Ambos negativos: nó estável. Ambos positivos: nó instável. Sinais opostos: sela. Complexos $\alpha \pm i\beta$: espiral, estável exatamente quando $\alpha < 0$, centro quando $\alpha = 0$. Um autovalor nulo dá uma reta inteira de equilíbrios em vez de um ponto isolado.
