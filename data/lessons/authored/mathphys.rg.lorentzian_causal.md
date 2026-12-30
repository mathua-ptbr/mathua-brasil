# Variedades lorentzianas, cones de luz e estrutura causal

A relatividade geral modela o espaço-tempo não como uma variedade riemanniana definida positiva, mas como uma variedade suave $n$-dimensional $M$ equipada com um tensor métrico simétrico não degenerado $g$ de assinatura lorentziana $(-, +, \dots, +)$ (adotamos a assinatura "mostly plus" da RG $(-, +, +, +)$ com $c = 1$; textos de física de partículas negam $g$ para $(+, -, -, -)$). Como $g$ é indefinida, cada espaço tangente $T_p M$ se divide nitidamente em três regimes invariantes separados pelo **cone de luz**: vetores tipo tempo ($g(v, v) < 0$), vetores nulos/tipo luz ($g(v, v) = 0, v \neq 0$) e vetores tipo espaço ($g(v, v) > 0$). Esse campo de cones de luz dita a causalidade globalmente: nenhuma partícula massiva ou sinal pode escapar do futuro causal de seu evento de emissão.

## Classificação causal e a desigualdade de Cauchy-Schwarz reversa

Em $(T_p M, g_p)$ com assinatura $(-, +, +, +)$, um vetor $v$ é **tipo tempo** se $g_p(v, v) < 0$, **nulo** se $g_p(v, v) = 0$ ($v \neq 0$) e **tipo espaço** se $g_p(v, v) > 0$. O conjunto dos vetores tipo tempo tem duas componentes abertas convexas disjuntas (cones futuro e passado); uma **orientação temporal** é uma escolha global contínua do cone futuro em $M$ (equivalentemente, um campo vetorial tipo tempo $T$ que não se anula em nenhum ponto). Diferentemente dos produtos internos euclidianos, em que $|u\cdot v| \le \|u\|\,\|v\|$, dois vetores tipo tempo $u, v$ dirigidos ao futuro obedecem à **desigualdade de Cauchy-Schwarz reversa**: $|g(u, v)| = -g(u, v) \ge \sqrt{-g(u, u)}\sqrt{-g(v, v)}$, com igualdade se e somente se $u$ e $v$ são colineares!

## Futuro cronológico, futuro causal e hiperbolicidade global

Uma curva suave por partes $\gamma \colon [a, b] \to M$ é **tipo tempo dirigida ao futuro** (respectivamente **causal**) se $\gamma'(s)$ é tipo tempo dirigida ao futuro (respectivamente tipo tempo ou nula) em todos os pontos. O **futuro cronológico** $I^+(p)$ é o conjunto dos pontos alcançáveis a partir de $p$ por uma curva tipo tempo dirigida ao futuro, enquanto o **futuro causal** $J^+(p)$ inclui curvas nulas e o próprio $p$. Patologias causais (como curvas tipo tempo fechadas) são excluídas pela hierarquia causal: no topo está a **hiperbolicidade global**, caracterizada pela existência de uma **hipersuperfície de Cauchy** $\Sigma$ intersectada exatamente uma vez por toda curva tipo tempo inextensível, garantindo a boa colocação de equações de onda hiperbólicas em $M$.

## Invariância conforme dos cones de luz

Reescalar uma métrica lorentziana por uma função suave estritamente positiva $\tilde{g} = \Omega^2 g$ ($\Omega > 0$) altera comprimentos próprios e curvatura, mas deixa o sinal de $g(v, v)$ completamente inalterado! Assim, **transformações conformes preservam cones de luz, geodésicas nulas (a menos de reparametrização) e toda a estrutura causal** $I^\pm(p)$ e $J^\pm(p)$, razão pela qual os diagramas de Penrose mapeiam fielmente espaços-tempo infinitos em regiões compactas limitadas.

## Definição

Uma **variedade lorentziana** (ou **espaço-tempo** quando conexa e orientada no tempo) é uma variedade suave $n$-dimensional $M$ ($n \ge 2$) equipada com um $(0, 2)$-tensor simétrico suave $g$ de assinatura $(-, +, \dots, +)$ em todo $p \in M$. Em $n = 4$ dimensões, o **intervalo de espaço-tempo** de um deslocamento $v \in T_p M$ é $ds^2 = g_p(v, v)$: tipo tempo se $ds^2 < 0$ (tempo próprio $d\tau = \sqrt{-ds^2}$), nulo se $ds^2 = 0$ ($v \neq 0$) e tipo espaço se $ds^2 > 0$.

## Teorema

**Desigualdades de Cauchy-Schwarz reversa e triangular reversa.** Seja $(V, g)$ um espaço vetorial lorentziano de assinatura $(-, +, \dots, +)$ e sejam $u, v \in V$ vetores tipo tempo dirigidos ao futuro ($g(u, u) < 0$, $g(v, v) < 0$, $g(u, v) < 0$). Definindo $\|w\|_L = \sqrt{-g(w, w)} > 0$:
1. $-g(u, v) \ge \|u\|_L\,\|v\|_L$, com igualdade se e somente se $u$ e $v$ são múltiplos escalares positivos;
2. $\|u + v\|_L \ge \|u\|_L + \|v\|_L$, com igualdade se e somente se $u$ e $v$ são colineares.

## Demonstração

Escolha uma base lorentziana ortonormal $\{e_0, e_1, \dots, e_{n-1}\}$ ($g(e_0, e_0) = -1$, $g(e_i, e_i) = +1$) tal que $u = \|u\|_L e_0$ (possível tomando $e_0 = u/\|u\|_L$ e estendendo ortogonalmente no complemento ortogonal definido positivo $u^\perp$). Expanda $v = v^0 e_0 + \mathbf{v}$, em que $\mathbf{v} \in u^\perp$ tem norma quadrada euclidiana $|\mathbf{v}|^2 = g(\mathbf{v}, \mathbf{v}) \ge 0$. Como $v$ é tipo tempo dirigido ao futuro, $g(u, v) = -\|u\|_L v^0 < 0$ implica $v^0 > 0$; $g(v, v) = -(v^0)^2 + |\mathbf{v}|^2 = -\|v\|_L^2$ fornece
$$v^0 = \sqrt{\|v\|_L^2 + |\mathbf{v}|^2} \ge \|v\|_L,$$
com igualdade se e somente se $\mathbf{v} = 0$ (isto é, $v$ é um múltiplo positivo de $u$). Multiplicando por $\|u\|_L$ obtém-se imediatamente $-g(u, v) = \|u\|_L v^0 \ge \|u\|_L \|v\|_L$, provando (1).

Para (2), calcule $\|u + v\|_L^2 = -g(u + v, u + v)$ usando (1):
$$\|u + v\|_L^2 = -g(u, u) - 2g(u, v) - g(v, v) = \|u\|_L^2 + 2(-g(u, v)) + \|v\|_L^2 \ge \|u\|_L^2 + 2\|u\|_L\|v\|_L + \|v\|_L^2 = \bigl(\|u\|_L + \|v\|_L\bigr)^2.$$
Tomando raízes quadradas positivas, obtém-se $\|u + v\|_L \ge \|u\|_L + \|v\|_L$, com igualdade se e somente se $-g(u, v) = \|u\|_L\|v\|_L$, isto é, $u$ e $v$ são colineares. Fisicamente, este é o **paradoxo dos gêmeos**: uma linha de mundo inercial reta $u + v$ acumula estritamente MAIS tempo próprio do que uma linha de mundo dobrada de dois segmentos $u$ seguida de $v$!

## Exemplo resolvido

No espaço-tempo de Minkowski $(\mathbb{R}^{1,3}, \eta = \operatorname{diag}(-1, 1, 1, 1))$ com $c = 1$, considere dois vetores dirigidos ao futuro $u = (5, 3, 0, 0)$ e $v = (13, 0, 12, 0)$. Verifique seus tipos causais e tempos próprios:
$$g(u, u) = -25 + 9 = -16 < 0 \implies \|u\|_L = 4, \qquad g(v, v) = -169 + 144 = -25 < 0 \implies \|v\|_L = 5.$$
Ambos são tipo tempo. Calcule $-g(u, v) = 5(13) - 3(0) - 0(12) = 65 \ge 4 \times 5 = 20$. Para a soma $u + v = (18, 3, 12, 0)$, o tempo próprio inercial é
$$\|u + v\|_L = \sqrt{18^2 - 3^2 - 12^2} = \sqrt{324 - 9 - 144} = \sqrt{171} \approx 13{,}077 > 4 + 5 = 9,$$
verificando a desigualdade triangular reversa estrita.

## Contraexemplo

Se $u$ e $v$ são **tipo espaço** (abandonando a hipótese tipo tempo), TANTO a desigualdade de Cauchy-Schwarz reversa QUANTO a desigualdade triangular reversa falham! Tome $u = (0, 1, 0, 0)$ e $v = (1, 1, 0, 0)$: aqui $u$ é tipo espaço ($g(u, u) = +1$), $v$ é nulo ($g(v, v) = 0$) e $g(u, v) = 1$, enquanto para $w_1 = (0, 3, 0, 0)$ e $w_2 = (0, 0, 4, 0)$ tipo espaço, $g(w_1, w_2) = 0 < \sqrt{9}\sqrt{16} = 12$ obedece à desigualdade euclidiana comum! Do mesmo modo, abandonar a **hiperbolicidade global** permite curvas tipo tempo fechadas: identifique $(t, x) \sim (t + 2\pi, x)$ no espaço de Minkowski 2D $\mathbb{R}^{1,1}$ para obter o cilindro plano $S^1 \times \mathbb{R}$, em que todo evento está em seu próprio futuro cronológico ($p \in I^+(p)$) e não existe hipersuperfície de Cauchy.

### Erro comum

Estudantes frequentemente dizem que um vetor nulo $k \neq 0$ com $g(k, k) = 0$ tem "comprimento zero e, portanto, é ortogonal a si mesmo apenas se $k = 0$." Na geometria lorentziana, todo vetor nulo não nulo é ortogonal a si mesmo ($g(k, k) = 0$); de modo ainda mais contraintuitivo, qualquer vetor ortogonal a um vetor tipo tempo DEVE ser tipo espaço (ou zero), enquanto uma hipersuperfície nula (como o horizonte de eventos de um buraco negro) contém seu próprio vetor normal!

## Conceitos relacionados

Esta aula se baseia em Métricas riemannianas e Relatividade especial e transformações de Lorentz. Ela fornece a base para Geodésicas do espaço-tempo, tempo próprio e desvio geodésico.
