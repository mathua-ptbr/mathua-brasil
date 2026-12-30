# Interferência em filmes finos e deslocamentos de fase

Bolhas de sabão iridescentes, manchas de óleo em estradas molhadas e revestimentos antirreflexo de lentes surgem todos da interferência entre a luz refletida nas superfícies frontal e traseira de uma camada dielétrica fina. Filmes finos combinam duas fontes de fase: a diferença de caminho óptico $2 n_2 t\cos\theta_t$ dentro do filme de índice $n_2$ e espessura $t$, mais uma inversão de fase de $\pi$ sempre que a luz se reflete em um meio de índice maior. Contar com precisão as inversões de fase nas fronteiras é o passo fundamental em todo cálculo de filme fino.

## Deslocamentos de fase na reflexão nas fronteiras

Em incidência quase normal, a reflexão do meio $n_a$ contra o meio $n_b$ adiciona um deslocamento de fase de $\pi$ (caminho equivalente a $\lambda/2$) se $n_b > n_a$ e 0 se $n_b < n_a$. Para uma pilha $n_1 | n_2 | n_3$, conte as inversões em cada interface: zero ou duas inversões dão $\Delta\phi_{\text{refl}} = 0$ líquido, enquanto exatamente uma inversão dá $\Delta\phi_{\text{refl}} = \pi$ líquido.

## Condições de interferência construtiva e destrutiva em incidência normal

Em incidência normal ($\theta_t = 0$), o caminho óptico de ida e volta é $2 n_2 t$. Com uma inversão de $\pi$ líquida (filme de sabão no ar, $n_1 = 1 < n_2 > n_3 = 1$), a reflexão construtiva obedece $2 n_2 t = (m + \frac{1}{2})\lambda$ e a destrutiva obedece $2 n_2 t = m\lambda$. Com zero ou duas inversões (revestimento antirreflexo $n_1 < n_2 < n_3$), a reflexão destrutiva ocorre em $2 n_2 t = (m + \frac{1}{2})\lambda$, dando espessura mínima de um quarto de onda $t_{\min} = \lambda/(4 n_2)$.

## Incidência oblíqua e franjas de cunha

No ângulo interno $\theta_t$, a diferença de caminho diminui para $2 n_2 t\cos\theta_t$, deslocando as cores refletidas para comprimentos de onda mais curtos à medida que o ângulo de visão aumenta. Em uma cunha de ar de pequeno ângulo $\alpha$ entre placas de vidro ($n = 1$, uma inversão), franjas escuras aparecem com espaçamento $\Delta x = \lambda/(2\alpha)$.

## Definição

Um filme de espessura $t > 0$ ($\mathrm{m}$, dimensão $L$) e índice $n_2$ situa-se entre $n_1$ e $n_3$ sob comprimento de onda $\lambda > 0$ ($\mathrm{m}$) no ângulo interno $\theta_t$. Defina $\Delta\phi_{\text{refl}} = \pi$ quando exatamente uma das condições $n_2 > n_1$ ou $n_3 > n_2$ for verdadeira; caso contrário, defina $\Delta\phi_{\text{refl}} = 0$. A fase total ($\mathrm{rad}$) é $\Delta\phi = (4\pi n_2 t\cos\theta_t)/\lambda + \Delta\phi_{\text{refl}}$; a reflexão construtiva obedece $\Delta\phi = 2\pi m$ e a destrutiva obedece $(2m + 1)\pi$.

## Dedução

Um raio incidente em $\theta_i$ refrata via $n_1\sin\theta_i = n_2\sin\theta_t$, percorre $2t/\cos\theta_t$ dentro do filme enquanto o raio frontal percorre $2t\tan\theta_t\sin\theta_i$ em $n_1$:
$$\Delta(\mathrm{OPL}) = \frac{2 n_2 t}{\cos\theta_t} - 2 n_1 t\tan\theta_t\sin\theta_i = \frac{2 n_2 t}{\cos\theta_t}(1 - \sin^2\theta_t) = 2 n_2 t\cos\theta_t.$$
Multiplicando por $2\pi/\lambda$ e somando $\Delta\phi_{\text{refl}}$ obtém-se $\Delta\phi$.

## Exemplo resolvido

Um revestimento de $\text{MgF}_2$ ($n_2 = 1.38$) sobre vidro ($n_3 = 1.52$) no ar ($n_1 = 1.00$) suprime a luz verde ($\lambda = 552\,\mathrm{nm}$) em incidência normal. Encontre $t_{\min}$.

1. Inversões de fase: ar para $\text{MgF}_2$ ($1.00 < 1.38$, inversão) e $\text{MgF}_2$ para vidro ($1.38 < 1.52$, inversão). Duas inversões se cancelam ($\Delta\phi_{\text{refl}} = 0$).
2. Condição destrutiva $2 n_2 t = (m + \frac{1}{2})\lambda$ em $m = 0$:
$$t_{\min} = \frac{\lambda}{4 n_2} = \frac{552\,\mathrm{nm}}{4 \times 1.38} = 100\,\mathrm{nm}.$$
Verificação de unidades: $\mathrm{nm}$ dividido pelo $n_2$ adimensional dá $\mathrm{nm}$.

## Casos limites e validade

Quando $t \to 0$ em um filme de sabão no ar, $2 n_2 t \to 0$ e a única inversão de $\pi$ dá interferência destrutiva completa, fazendo as regiões ultrafinas do sabão parecerem pretas. Quando $2 n_2 t$ excede o comprimento de coerência da fonte $L_c$, as franjas se desfazem. Pilhas dielétricas de alta refletância exigem somar todas as múltiplas reflexões internas, e não apenas dois raios.

### Erro comum

Os estudantes frequentemente omitem $n_2$ de $2 n_2 t$ ou aplicam a regra do filme de sabão $2 n t = m\lambda$ para reflexão escura a um revestimento antirreflexo sobre vidro. Sempre verifique ambas as fronteiras para $n_{\text{next}} > n_{\text{prev}}$ primeiro.

## Conceitos relacionados

Esta aula baseia-se em Coerência e interferência de dupla fenda de Young e Reflexão, refração e equações de Fresnel.
