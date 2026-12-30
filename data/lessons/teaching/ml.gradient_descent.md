# Descida do Gradiente

**Descida do gradiente:** Para parâmetros $w$ e perda $L$, repita $w \leftarrow w - \eta \nabla L(w)$: dê um passo no sentido oposto ao do gradiente, escalonado pela taxa de aprendizado $\eta$. O gradiente negativo é a direção local de descida mais íngreme.

## Resolvido: um passo do gradiente

Tome o peso $w = 1$, o gradiente $\nabla L = 2$ e a taxa de aprendizado 0,1:
1. Escalone o gradiente: $0,1 \cdot 2 = 0,2$.
2. Dê um passo no sentido oposto: $w \leftarrow 1 - 0,2 = 0,8$.
3. A perda cai: em $L = w^2$, ela diminui de 1 para 0,64.

Assim, cada passo troca informação do gradiente por redução da perda: pequeno, repetido, ladeira abaixo.

## Resolvido: custo estocástico versus em lote

Tome 1000 pontos de treino e minilotes de 32:
1. A descida do gradiente em lote calcula todos os 1000 gradientes e então dá 1 passo por época.
2. O SGD em minilotes dá $1000/32 \approx 31$ passos por época sobre estimativas ruidosas.
3. O SGD com uma amostra por atualização dá 1000 passos ruidosos por época: o mais rápido por passo, com a direção mais ruidosa.

Assim, o tamanho do lote troca a precisão do gradiente pela quantidade de atualizações: mais ruído por passo, muito mais passos por passagem.

## Quando a descida diverge

A mesma regra com $\eta$ grande demais ultrapassa o alvo: em $L = w^2$, partindo de $w = 1$ com $\eta = 1,5$, a atualização salta para $1 - 1,5\cdot 2 = -2$, e a perda cresce de 1 para 4. Grande demais diverge, pequena demais se arrasta; a taxa precisa ser ajustada entre os dois extremos.
