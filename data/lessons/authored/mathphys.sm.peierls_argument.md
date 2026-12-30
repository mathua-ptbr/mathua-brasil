# Argumento de contorno de Peierls para a transição de fase do modelo de Ising em 2D

Por que a cadeia de Ising unidimensional permanece desordenada em toda temperatura positiva, enquanto o modelo de Ising na rede quadrada bidimensional se magnetiza espontaneamente abaixo de uma temperatura crítica $T_c > 0$? Em 1936, Rudolf Peierls deu uma resposta surpreendentemente geométrica — tornada completamente rigorosa por Griffiths e Dobrushin — baseada na competição entre **energia e entropia das paredes de domínio** (contornos). Inverter um aglomerado de spins dentro de um mar de spins $+1$ custa energia proporcional ao perímetro $|\gamma|$ do contorno que o envolve, enquanto o número de contornos de comprimento $|\gamma|$ cresce exponencialmente como no máximo $3^{|\gamma|}$. A temperatura suficientemente baixa, a penalidade de Boltzmann $e^{-2\beta J |\gamma|}$ esmaga a entropia combinatória $3^{|\gamma|}$, fixando a magnetização do volume estritamente positiva!

## Contornos na rede dual e custo de energia

Considere o modelo de Ising ferromagnético bidimensional com interação entre primeiros vizinhos ($J > 0, h = 0$) em uma caixa quadrada finita $\Lambda \Subset \mathbb{Z}^2$ com **condição de contorno todos-mais** ($\eta \equiv +1$ fora de $\Lambda$). Entre cada par de spins vizinhos opostos ($\sigma_x \sigma_y = -1$), desenhe o segmento unitário na rede dual $(\mathbb{Z} + \frac{1}{2})^2$ perpendicular à aresta $\{x, y\}$. Como todo vértice dual tem um número par de segmentos incidentes (0, 2 ou 4), o conjunto de ligações discordantes se decompõe em laços poligonais fechados chamados **contornos de Peierls** $\gamma$. Cada segmento unitário de $\gamma$ inverte uma ligação de $-J$ para $+J$, elevando o hamiltoniano em $2J$; portanto, um contorno de comprimento $|\gamma| = \ell$ carrega um custo de energia exato $\Delta E(\gamma) = 2J\ell$!

## Bijeção de inversão de spins e o limitante de probabilidade de Peierls

Para limitar a probabilidade $\mu_\Lambda^{+}(\sigma_0 = -1)$ de que o spin na origem discorde da fronteira $+1$, observe que sempre que $\sigma_0 = -1$, ao menos um contorno de Peierls $\gamma$ deve envolver a origem (já que todos os spins de fronteira são $+1$). Para qualquer contorno fixo $\gamma$, defina a bijeção $\Phi_\gamma$ sobre as configurações que contêm $\gamma$ que inverte todos os spins estritamente dentro de $\gamma$, deixando os spins exteriores intactos. Essa bijeção **apaga** $\gamma$ de forma limpa, sem criar ou destruir qualquer outro contorno, baixando a energia em exatamente $2J|\gamma|$! Consequentemente,
$$\mu_\Lambda^{+}(\gamma \text{ ocorre}) = \frac{\sum_{\sigma \ni \gamma} e^{-\beta H_\Lambda^+(\sigma)}}{\sum_{\sigma} e^{-\beta H_\Lambda^+(\sigma)}} \le \frac{\sum_{\sigma \ni \gamma} e^{-\beta H_\Lambda^+(\sigma)}}{\sum_{\sigma \ni \gamma} e^{-\beta H_\Lambda^+(\Phi_\gamma(\sigma))}} = e^{-2\beta J |\gamma|}.$$

## Balanço energia-entropia e prova da magnetização espontânea

Quantos contornos fechados de comprimento par $\ell \ge 4$ envolvem a origem 0? Qualquer contorno desse tipo deve cruzar o semieixo positivo $x$ em algum ponto semi-inteiro $(k + \frac{1}{2}, 0)$ com $0 \le k < \ell/2$ (no máximo $\ell/2$ posições iniciais); cada passo dual subsequente escolhe entre no máximo 3 direções (nunca retrocedendo; ainda mais restritivamente, $3^{\ell - 1}$). Assim, o número $N(\ell)$ de contornos de comprimento $\ell$ que envolvem a origem obedece $N(\ell) \le \frac{\ell}{2}\cdot 3^{\ell - 1} < \ell \cdot 3^\ell$. Somando $\mu_\Lambda^{+}(\gamma)$ sobre todos os contornos que envolvem a origem, obtemos
$$\mu_\Lambda^{+}(\sigma_0 = -1) \le \sum_{\ell = 4, 6, 8, \dots} N(\ell)\,e^{-2\beta J \ell} \le \sum_{\ell = 4, 6, \dots} \ell\bigl(3e^{-2\beta J}\bigr)^\ell.$$
Sempre que $3e^{-2\beta J} < 1$ (isto é, $\beta J > \frac{1}{2}\ln 3$) e suficientemente grande para que a série some estritamente abaixo de $1/2$, obtemos $\langle \sigma_0 \rangle_\Lambda^{+} = 1 - 2\mu_\Lambda^{+}(\sigma_0 = -1) > 0$ **uniformemente em $\Lambda$**, provando $\mu^+ \neq \mu^-$ e uma transição de fase em 2D!

## Definição

Para uma configuração de Ising $\sigma \in \{-1, +1\}^\Lambda$ com condições de contorno $+$ em $\Lambda \Subset \mathbb{Z}^2$, um **contorno de Peierls** $\gamma$ é um laço fechado conexo de arestas unitárias na rede dual $(\mathbb{Z} + \frac{1}{2})^2$ que separa spins $+1$ de spins $-1$ (resolvendo vértices de valência 4 por uma regra de divisão consistente fixada). Seu **comprimento** $|\gamma|$ é o número de arestas duais em $\gamma$ (sempre um inteiro par $\ge 4$ em $\mathbb{Z}^2$).

## Teorema

**Teorema de Peierls (transição de fase do modelo de Ising em 2D).** Para o modelo de Ising ferromagnético bidimensional com interação entre primeiros vizinhos em $\mathbb{Z}^2$ com campo magnético nulo ($h = 0, J > 0$), existe uma temperatura inversa finita $\beta_0 < \infty$ tal que, para todo $\beta > \beta_0$,
$$\lim_{\Lambda \uparrow \mathbb{Z}^2} \langle \sigma_0 \rangle_\Lambda^{+} = m^{*}(\beta) > 0,$$
enquanto, por simetria de inversão de spins, $\lim_{\Lambda \uparrow \mathbb{Z}^2} \langle \sigma_0 \rangle_\Lambda^{-} = -m^{*}(\beta) < 0$. Logo, $|\mathcal{G}(\gamma)| \ge 2$ e ocorre quebra espontânea de simetria.

## Prova

Seja $\mathcal{C}_0$ o conjunto de todos os contornos fechados na rede dual que envolvem a origem $0 \in \Lambda$. Se $\sigma_0 = -1$, como $\eta \equiv +1$ em $\Lambda^c$, o aglomerado conexo finito de spins $-1$ que contém 0 tem um contorno de fronteira externo $\gamma \in \mathcal{C}_0$. Pela desigualdade da união,
$$\mu_\Lambda^{+}(\sigma_0 = -1) \le \sum_{\gamma \in \mathcal{C}_0} \mu_\Lambda^{+}(\gamma \in \Gamma(\sigma)).$$
Para cada $\gamma \in \mathcal{C}_0$ fixado, seja $E_\gamma = \{\sigma \in \Omega_\Lambda : \gamma \in \Gamma(\sigma)\}$ e defina a aplicação de inversão de spins $\Phi_\gamma \colon E_\gamma \to \Omega_\Lambda$ que reverte $\sigma_x \mapsto -\sigma_x$ para todo $x \in \operatorname{Int}(\gamma)$ e deixa $\sigma_x$ inalterado fora de $\gamma$. Claramente $\Phi_\gamma$ é injetora. Além disso, inverter todos os spins dentro de $\gamma$ preserva o sinal relativo de toda ligação interior e de toda ligação exterior, ao mesmo tempo que alinha toda ligação que cruza $\gamma$ (mudando $\sigma_x\sigma_y = -1$ para $+1$). Logo, $H_\Lambda^{+}(\Phi_\gamma(\sigma)) = H_\Lambda^{+}(\sigma) - 2J|\gamma|$, de modo que $e^{-\beta H_\Lambda^+(\sigma)} = e^{-2\beta J|\gamma|}e^{-\beta H_\Lambda^+(\Phi_\gamma(\sigma))}$. Somando sobre $\sigma \in E_\gamma$, obtemos
$$\mu_\Lambda^{+}(E_\gamma) = \frac{\sum_{\sigma \in E_\gamma} e^{-2\beta J|\gamma|}e^{-\beta H_\Lambda^+(\Phi_\gamma(\sigma))}}{\sum_{\omega \in \Omega_\Lambda} e^{-\beta H_\Lambda^+(\omega)}} \le e^{-2\beta J|\gamma|} \frac{\sum_{\omega \in \Phi_\gamma(E_\gamma)} e^{-\beta H_\Lambda^+(\omega)}}{\sum_{\omega \in \Omega_\Lambda} e^{-\beta H_\Lambda^+(\omega)}} \le e^{-2\beta J|\gamma|}.$$
Para qualquer $\ell \ge 4$ par, um contorno $\gamma \in \mathcal{C}_0$ de comprimento $\ell$ cruza o raio $[0, \infty) \times \{0\}$ em algum ponto $(k + \frac{1}{2}, 0)$ com $0 \le k \le \frac{\ell}{2} - 1$ (no máximo $\ell/2$ escolhas) e é traçado como um caminho sem retrocesso de $\ell$ passos a partir dessa aresta vertical (no máximo $3^{\ell - 1}$ escolhas). Fazendo $x = 3e^{-2\beta J} < 1$,
$$\mu_\Lambda^{+}(\sigma_0 = -1) \le \sum_{m=2}^{\infty} m\cdot 3^{2m-1} e^{-4\beta J m} = \frac{1}{3}\sum_{m=2}^{\infty} m (x^2)^m = \frac{x^4(2 - x^2)}{3(1 - x^2)^2}.$$
Como o lado direito é independente de $\Lambda$ e tende a 0 quando $\beta \to \infty$ ($x \to 0$), existe $\beta_0$ (explicitamente $x \le 0{,}72$, isto é, $\beta J \ge 0{,}72$) tal que $\mu_\Lambda^{+}(\sigma_0 = -1) < 1/2$ para todo $\Lambda \ni 0$. Logo, $\langle \sigma_0 \rangle_\Lambda^{+} = 1 - 2\mu_\Lambda^{+}(\sigma_0 = -1) > 0$ uniformemente em $\Lambda$, provando $m^{*}(\beta) > 0$.

## Exemplo resolvido

Considere um bloco retangular de $3 \times 4$ spins invertidos $(-1)$ imerso em um mar de spins $+1$ em $\mathbb{Z}^2$ com acoplamento $J = 2$. Seu contorno de Peierls envolvente é um retângulo dual de perímetro $\ell = 2(3 + 4) = 14$. A penalidade de energia exata por inverter esse aglomerado é
$$\Delta E = 2J\ell = 2(2)(14) = 56.$$
À temperatura inversa $\beta = 0{,}5$, o limitante superior de Peierls para a probabilidade desse contorno específico é $e^{-2\beta J\ell} = e^{-2(0{,}5)(2)(14)} = e^{-28}$. Para a soma geral de Peierls com $x = 3e^{-2\beta J}$, fazendo $\beta J = 1$, obtemos $x = 3e^{-2} \approx 0{,}4060$ e $x^2 \approx 0{,}1648$, o que fornece o limitante rigoroso $\mu_\Lambda^{+}(\sigma_0 = -1) \le \frac{(0{,}1648)^2(2 - 0{,}1648)}{3(1 - 0{,}1648)^2} \approx 0{,}0238$, o que força a magnetização $\langle \sigma_0 \rangle^{+} \ge 1 - 2(0{,}0238) = 0{,}9524 > 0$!

## Contraexemplo

Por que o argumento de Peierls **falha na dimensão $d = 1$**? Em um intervalo finito $\{-L, \dots, L\} \subset \mathbb{Z}$ com condições de contorno $+$, inverter um intervalo contíguo de spins $-1$ que contém a origem cria apenas **duas** dobras de parede de domínio (em $-a - \frac{1}{2}$ e $+b + \frac{1}{2}$), de modo que o custo de energia é $\Delta E = 4J$ **independente do tamanho do aglomerado**! Enquanto isso, o número de posições para essas duas dobras cresce como $L^2 \to \infty$ quando $L \to \infty$. Assim, $\sum \text{entropia} \cdot e^{-4\beta J} \sim L^2 e^{-4\beta J} \to \infty$ para todo $\beta > 0$ finito: a entropia sempre supera o custo de energia constante em 1D, destruindo a ordem de longo alcance em toda $T > 0$!

### Erro comum

Os estudantes frequentemente confundem o limiar de Peierls $\beta_0$ (onde o limitante superior de $\mu^+(\sigma_0 = -1)$ cruza $1/2$) com o ponto crítico exato de Onsager $\beta_c J = \frac{1}{2}\ln(1 + \sqrt{2}) \approx 0{,}4407$. O limitante da união de Peierls é uma condição **suficiente** para a ordenação ($\beta_0 J \approx 0{,}72 > \beta_c J$), porque superconta caminhos com autointerseção e descarta as sobreposições negativas de inclusão-exclusão entre múltiplos contornos; seu propósito é provar rigorosamente que $T_c > 0$, e não calcular $T_c$ exatamente.

## Conceitos relacionados

Esta aula se baseia em Estados de Gibbs de volume infinito e equações DLR e na Solução por matriz de transferência do modelo de Ising unidimensional. É o arquétipo das expansões de contorno a baixa temperatura de Pirogov-Sinai em mecânica estatística.
