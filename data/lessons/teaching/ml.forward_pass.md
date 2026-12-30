# A Passagem Direta

**Passagem direta:** Para entradas da camada $a$, calcule $z = Wa + b$ e então $a' = \sigma(z)$, camada após camada, da entrada à saída. Ela transforma dados em previsões e na perda que a retropropagação diferencia em seguida.

## Exemplo resolvido: uma camada identidade

Tome $W=[[1, 0], [0, 1]]$ (identidade), $b=[0, 0]$, entrada $x=[2, 3]$, ativação $\sigma$ a identidade:
1. Multiplique: $Wx = [1\cdot 2 + 0\cdot 3,\; 0\cdot 2 + 1\cdot 3] = [2, 3]$.
2. Some o viés: $[2, 3] + [0, 0] = [2, 3]$.
3. Aplique $\sigma$: a identidade deixa $[2, 3]$ inalterado.

Assim, uma camada com pesos identidade e viés nulo passa sua entrada sem alteração, o caso base sobre o qual toda computação mais profunda se constrói.

## Exemplo resolvido: uma camada ReLU

Tome $W=[[1, -1]]$, $b=[0]$, $x=[2, 5]$, $\sigma = \text{ReLU}$:
1. Multiplique e some: $z = 1\cdot 2 + (-1)\cdot 5 + 0 = -3$.
2. Aplique ReLU: $\max(0, -3) = 0$.
3. O neurônio fica silencioso: sua saída 0 não carrega sinal para a próxima camada.

Assim, cada camada é apenas um mapa afim mais uma não linearidade ponto a ponto, repetidos: a saída de uma camada é a entrada da camada seguinte.

## Antes da retropropagação

A passagem direta precisa terminar antes que os gradientes existam: as previsões alimentam a perda, a perda alimenta a varredura reversa. A ordem é sempre entrada, depois passagem direta, depois perda, depois retropropagação, depois a atualização por descida do gradiente, nunca invertida.
