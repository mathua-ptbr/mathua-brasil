# O Perceptron

**Perceptron:** Para entradas $x$ e pesos $w$ com viés $b$, a saída é $\text{step}(w \cdot x + b)$: 1 quando a soma ponderada mais o viés é positiva, 0 caso contrário. É a unidade neural mais simples, uma pontuação linear seguida de um limiar.

## Resolvido: uma computação direta

Tome os pesos $w=[1, 2]$, as entradas $x=[3, 4]$, viés $-10$:
1. Calcule o produto escalar: $1\cdot 3 + 2\cdot 4 = 11$.
2. Some o viés: $11 - 10 = 1$.
3. Aplique o degrau: 1 é positivo, então o perceptron produz 1.

Assim, o viés desloca a fronteira de decisão: sem ele, a soma 11 ainda daria 1, mas um viés de $-12$ inverteria a mesma entrada para 0.

## Resolvido: por que o XOR precisa de mais

Um único perceptron traça uma única reta, então separa apenas conjuntos linearmente separáveis:
1. O AND é separável: $w=[1, 1]$, $b=-1.5$ produz as saídas 0, 0, 0, 1 nos quatro cantos, correto.
2. O XOR rotula cantos opostos da mesma forma: nenhuma reta coloca $(0,1)$ e $(1,0)$ de um lado com $(0,0)$ e $(1,1)$ do outro.
3. Logo, nenhuma escolha de $w$ e $b$ resolve o XOR; verifique: qualquer reta que deixe $(0,0)$ em 0 e $(1,1)$ em 0 prende um dos cantos de valor 1 no lado errado.

Assim, unidades de limiar linear se compõem em redes multicamadas: uma camada oculta de dois perceptrons resolve o XOR.

## Quando o degrau não é suficiente

A ativação degrau tem gradiente nulo em quase toda parte, então não pode ser treinada por descida do gradiente. Substituições por sigmoide ou ReLU mantêm a mesma frente de soma ponderada, mas propagam uma derivada utilizável para trás; a ideia do perceptron sobrevive, o limiar não.
