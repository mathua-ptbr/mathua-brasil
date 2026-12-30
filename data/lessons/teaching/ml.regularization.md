# Regularização (Decaimento de Peso L2)

**Regularização:** Treine com $L = L_{\text{data}} + \lambda\lVert w\rVert^2$: ajuste aos dados mais uma penalidade $\lambda$ vezes o quadrado do tamanho dos pesos. O termo de penalidade puxa os pesos em direção a zero a cada passo, combatendo a memorização do ruído.

## Resolvido: o gradiente da penalidade

Tome o peso $w = 5,2$ com intensidade $\lambda = 0,1$:
1. Derive a penalidade: $d/dw\, \lambda w^2 = 2\lambda w = 2\cdot 0,1\cdot 5,2 = 1,04$.
2. A atualização subtrai esse puxão: mesmo com gradiente dos dados nulo, $w$ encolhe em $0,1\cdot 1,04 \approx 0,10$ a uma taxa de 0,1.
3. Pesos grandes sentem um puxão grande, pesos minúsculos quase não sentem nada; o encolhimento é proporcional ao tamanho.

Assim, L2 é decaimento de peso com taxa de decaimento definida por $\lambda$: quanto maior o peso, mais forte o puxão para dentro.

## Resolvido: ajustando a intensidade

Tome um ajuste linear $y = wx$ sobre pontos ruidosos em que o ajuste sem regularização chega a $w = 5,2$:
1. Com $\lambda = 0$: $w$ permanece 5,2, ajustando o ruído, erro de treino baixo, erro de teste alto.
2. Com $\lambda = 0,1$: o puxão estabiliza $w$ perto de 3,1, suavizando o ajuste e reduzindo o erro de teste.
3. Com $\lambda = 10$: $w$ colapsa perto de 0, subajustando ambos os conjuntos.

Assim, $\lambda$ regula a capacidade: pequeno demais sobreajusta, grande demais subajusta, e o conjunto de validação escolhe o meio-termo.

## Quando as penalidades prejudicam

Com dados limpos e abundantes, a penalidade enviesa um bom ajuste: encolher pesos já corretos adiciona erro sem ganho de variância. Regularize onde os dados são escassos ou ruidosos, não onde o conjunto de treino já fixa bem a função.
