# Detalhes do Otimizador Adam

**Adam:** Acompanha um primeiro momento $m$ (gradiente médio, momento) e um segundo momento $v$ (gradiente quadrático médio, escala no estilo RMSProp), corrige ambos pelo viés e atualiza $w \leftarrow w - \eta\hat{m}/(\sqrt{\hat{v}}+\epsilon)$. Padrões $\beta_1 = 0,9$, $\beta_2 = 0,999$, $\epsilon = 10^{-8}$: passo adaptativo por peso.

## Resolvido: a primeira atualização

Considere o primeiro passo $t = 1$ com gradiente $g = 2$, $m = 0$, $v = 0$, $\eta = 0,1$:
1. Atualize os momentos: $m = 0,9\cdot 0 + 0,1\cdot 2 = 0,2$; $v = 0,999\cdot 0 + 0,001\cdot 4 = 0,004$.
2. Corrija pelo viés (as médias iniciais começam em zero): $\hat{m} = 0,2/(1-0,9) = 2$; $\hat{v} = 0,004/(1-0,999) = 4$.
3. Passo: $0,1\cdot 2/(\sqrt{4}+\epsilon) = 0,1$, a correção recuperou exatamente a escala verdadeira do gradiente.

Portanto, a correção de viés importa desde o início: sem ela, o primeiro passo usaria $m = 0,2$ bruto e avançaria a um décimo do tamanho pretendido.

## Resolvido: por que os momentos se adaptam

Considere gradientes alternando $+5, -5$ pelas paredes do vale com um $+0,3$ constante ladeira abaixo:
1. O primeiro momento faz as paredes tenderem a zero em média, enquanto o 0,3 se acumula; o momento amortece a oscilação e mantém a descida.
2. O segundo momento registra a variância das paredes $\approx 25$, então os passos nas paredes são escalados por $1/5$, enquanto a direção ladeira abaixo é escalada de forma maior.
3. Cada peso recebe, assim, sua própria taxa efetiva $\eta/\sqrt{v}$: direções íngremes e ruidosas são freadas, direções estáveis e silenciosas são promovidas.

Portanto, Adam é momento mais normalização por peso: direção vinda de $m$, tamanho do passo vindo de $v$.

## Quando o Adam não é a resposta

A escala adaptativa pode generalizar pior do que o SGD puro com momento em algumas tarefas de visão computacional, e a posição do $\epsilon$ importa em baixa precisão. Use Adam como padrão para prototipagem rápida e gradientes esparsos; mude para SGD ajustado onde a generalização final domina.
