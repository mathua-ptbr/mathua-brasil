# Expansões de alta temperatura e de aglomerados

Enquanto os contornos de Peierls controlam modelos de rede a baixa temperatura ($\beta \gg 1$), o regime oposto de alta temperatura ($\beta \ll 1$) exige uma expansão convergente complementar em torno do estado independente de temperatura infinita. Usando a identidade exata de Ising $e^{\beta J \sigma_x \sigma_y} = \cosh(\beta J)(1 + \sigma_x\sigma_y\tanh(\beta J))$, a função de partição se converte em um gás de **polímeros** geométricos (subgrafos conexos ou laços eulerianos fechados) cujos pesos se anulam como $(\tanh\beta J)^{|E|}$. A **expansão de aglomerados de Kotecky-Preiss** leva o logaritmo dessa função de partição de polímeros a uma série absolutamente convergente sobre aglomerados conexos de polímeros sobrepostos, provando a analiticidade da energia livre, a unicidade do estado de Gibbs e o decaimento exponencial das correlações a alta temperatura!

## Expansão gráfica de alta temperatura do modelo de Ising

Considere o modelo de Ising com campo nulo em um grafo finito $G = (\Lambda, E)$ com acoplamento $J$. Como $\sigma_x\sigma_y \in \{-1, +1\}$, cada fator de Boltzmann de ligação se expande exatamente como
$$e^{\beta J \sigma_x \sigma_y} = \cosh(\beta J)\bigl(1 + t\,\sigma_x\sigma_y\bigr), \qquad t = \tanh(\beta J).$$
Multiplicando sobre todas as arestas $e \in E$ e expandindo o produto sobre subconjuntos de arestas $A \subset E$ obtém-se $Z_\Lambda = (\cosh\beta J)^{|E|}\sum_{A \subset E} t^{|A|} \sum_{\sigma \in \{\pm 1\}^\Lambda} \prod_{\{x, y\} \in A} \sigma_x\sigma_y$. Somando sobre $\sigma_x = \pm 1$ produz 2 se o grau $\deg_A(x)$ for **par** e 0 se $\deg_A(x)$ for **ímpar**! Assim, apenas **subgrafos eulerianos** (coleções de laços fechados disjuntos em arestas onde todo vértice tem grau par) sobrevivem:
$$Z_\Lambda = 2^{|\Lambda|}(\cosh\beta J)^{|E|}\sum_{A \subset E \text{ par}} t^{|A|}.$$
De modo análogo, o numerador de $\langle \sigma_u \sigma_v \rangle_\Lambda$ soma sobre subgrafos cujos ÚNICOS vértices de grau ímpar são $u$ e $v$ — mostrando imediatamente que $\langle \sigma_u \sigma_v \rangle_\Lambda = O(t^{\operatorname{dist}(u, v)})$!

## Modelos de polímeros e funções de Ursell

Abstraindo tanto os gases de laços de alta temperatura quanto os gases de contornos de Peierls de baixa temperatura, obtém-se um **modelo de polímeros**: um conjunto de objetos geométricos (polímeros) $\gamma \in \mathcal{P}$ com pesos pequenos $w(\gamma)$ e uma relação de incompatibilidade simétrica $\gamma \not\sim \gamma'$ (sobreposição). Sua função de partição é $\Xi_\Lambda = \sum_{\Gamma \text{ compatível}} \prod_{\gamma \in \Gamma} w(\gamma)$. Expandindo formalmente $\ln \Xi_\Lambda$ obtém-se a **expansão de aglomerados** sobre multiconjuntos ordenados (aglomerados) de polímeros:
$$\ln \Xi_\Lambda = \sum_{n=1}^{\infty} \frac{1}{n!}\sum_{(\gamma_1, \dots, \gamma_n) \in \mathcal{P}^n} \phi^T(\gamma_1, \dots, \gamma_n)\prod_{i=1}^n w(\gamma_i),$$
onde a **função de Ursell** $\phi^T(\gamma_1, \dots, \gamma_n)$ se anula a menos que o grafo de incompatibilidade sobre $\{\gamma_1, \dots, \gamma_n\}$ seja **conexo** (cancelando automaticamente todos os termos quadráticos em volume, de modo que $\ln\Xi_\Lambda$ é estritamente extensivo!).

## Critério de convergência de Kotecky-Preiss e decaimento exponencial

Kotecky e Preiss (1986) estabeleceram uma condição suficiente clara para a convergência absoluta da expansão de aglomerados: se existe uma função positiva $a(\gamma) > 0$ tal que, para todo polímero $\gamma$, $\sum_{\gamma' \not\sim \gamma} |w(\gamma')|e^{a(\gamma')} \le a(\gamma)$, então $\ln \Xi_\Lambda$ converge absoluta e uniformemente em $\Lambda$, provando a analiticidade da pressão $\psi(\beta)$ e o decaimento exponencial das correlações truncadas $|\langle \sigma_x; \sigma_y \rangle| \le C e^{-m|x-y|}$ a alta temperatura.

## Definição

Um **modelo de polímeros** consiste em um conjunto enumerável de polímeros $\mathcal{P}$, pesos complexos $w \colon \mathcal{P} \to \mathbb{C}$ e uma **relação de incompatibilidade** reflexiva e simétrica $\gamma \not\sim \gamma'$. Para $\Lambda \subset \mathcal{P}$ finito, a **função de partição de polímeros** é
$$\Xi_\Lambda = 1 + \sum_{k=1}^{\infty}\frac{1}{k!}\sum_{\substack{(\gamma_1, \dots, \gamma_k) \in \Lambda^k \\ \gamma_i \sim \gamma_j\,(i \neq j)}} \prod_{i=1}^{k} w(\gamma_i).$$
A **função de Ursell** de uma $n$-upla $(\gamma_1, \dots, \gamma_n)$ com grafo de incompatibilidade $G$ é $\phi^T(\gamma_1, \dots, \gamma_n) = \sum_{H \subset G \text{ gerador conexo}} (-1)^{|E(H)|}$ (com $\phi^T(\gamma_1) = 1$ e 0 se $G$ for desconexo).

## Teorema

**Teorema da Expansão de Aglomerados de Kotecky-Preiss.** Suponha que exista uma função $a \colon \mathcal{P} \to (0, \infty)$ tal que, para todo $\gamma \in \mathcal{P}$,
$$\sum_{\gamma' \not\sim \gamma} |w(\gamma')|\,e^{a(\gamma')} \le a(\gamma).$$
Então, para todo $\Lambda \subset \mathcal{P}$ finito, $\Xi_\Lambda \neq 0$ e a expansão de aglomerados
$$\ln \Xi_\Lambda = \sum_{n=1}^{\infty}\frac{1}{n!}\sum_{(\gamma_1, \dots, \gamma_n) \in \Lambda^n} \phi^T(\gamma_1, \dots, \gamma_n)\prod_{i=1}^{n} w(\gamma_i)$$
converge absolutamente, com cota de cauda de aglomerado fixado $\sum_{n \ge 1}\frac{1}{n!}\sum_{\gamma_1 \not\sim \gamma_0, \dots} |\phi^T(\gamma_1, \dots, \gamma_n)|\prod |w(\gamma_i)| \le a(\gamma_0)$ uniformemente em $\Lambda$.

## Demonstração

Provamos a identidade estrutural fundamental (para $n = 2$ e a cota geral de grafo-árvore) e a cota indutiva de fixação de Kotecky-Preiss. Primeiro, para um único sítio ou par incompatível: se $\gamma_1 \not\sim \gamma_2$, o grafo $G$ é uma única aresta com um único subgrafo gerador conexo (a própria aresta), logo $\phi^T(\gamma_1, \gamma_2) = -1$. Verificando $\ln(1 + w_1 + w_2) = (w_1 + w_2) - \frac{1}{2}(w_1 + w_2)^2 + \dots$: o coeficiente de $w_1 w_2$ é $\frac{1}{2!}\cdot 2\phi^T(\gamma_1, \gamma_2) = -1$, coincidindo com $\ln(1 + w_1 + w_2)$!

Em geral, seja $G$ o grafo de incompatibilidade sobre $\{1, \dots, n\}$. A **desigualdade de Penrose para grafos-árvore** limita a soma alternada sobre todos os subgrafos geradores conexos $H \subset G$ por uma soma sobre **árvores** geradoras $T \subset G$:
$$|\phi^T(\gamma_1, \dots, \gamma_n)| \le \sum_{T \subset G \text{ árvore geradora}} 1.$$
Para provar a cota de Kotecky-Preiss indutivamente no número de polímeros $|\Lambda|$, seja $b(\gamma) \ge 0$ e defina a soma fixada $S_\Lambda(\gamma_0) = \sum_{n=1}^{\infty}\frac{1}{n!}\sum_{\gamma_1, \dots, \gamma_n \in \Lambda} |\phi^T(\gamma_0, \gamma_1, \dots, \gamma_n)| \prod_{i=1}^n |w(\gamma_i)|$. Agrupando as árvores geradoras enraizadas em $\gamma_0$ pelos filhos $\gamma_1, \dots, \gamma_k$ adjacentes a $\gamma_0$ (todos incompatíveis com $\gamma_0$) obtém-se a desigualdade recursiva
$$S_\Lambda(\gamma_0) \le \sum_{k=1}^{\infty}\frac{1}{k!}\left(\sum_{\gamma' \not\sim \gamma_0} |w(\gamma')|\bigl(1 + S_\Lambda(\gamma')\bigr)\right)^k = \exp\!\left(\sum_{\gamma' \not\sim \gamma_0} |w(\gamma')|\bigl(1 + S_\Lambda(\gamma')\bigr)\right) - 1.$$
Por indução na ordem da série truncada $M$ (partindo de $S^{(0)} = 0 \le e^{a(\gamma)} - 1$), substituindo $1 + S^{(M)}(\gamma') \le e^{a(\gamma')}$ e aplicando a hipótese de Kotecky-Preiss $\sum_{\gamma' \not\sim \gamma_0} |w(\gamma')|e^{a(\gamma')} \le a(\gamma_0)$ preserva imediatamente $1 + S^{(M+1)}(\gamma_0) \le e^{a(\gamma_0)}$! Passando $M \to \infty$ prova-se a convergência absoluta e a cota uniforme $S_\Lambda(\gamma_0) \le e^{a(\gamma_0)} - 1$, garantindo $\Xi_\Lambda = \exp(\ln\Xi_\Lambda) \neq 0$ e a analiticidade em $w$.

## Exemplo resolvido

Considere a expansão de alta temperatura do modelo de Ising com campo nulo em uma única placa $2 \times 2$ (um ciclo de comprimento 4 com $|\Lambda| = 4$ sítios e $|E| = 4$ arestas) com $t = \tanh(\beta J) = 0,5$. Os únicos subconjuntos de arestas de grau par de um ciclo de comprimento 4 são o conjunto vazio ($|A| = 0$, 1 subgrafo) e o ciclo completo de comprimento 4 ($|A| = 4$, 1 subgrafo). Assim,
$$Z_{\text{plaq}} = 2^4 (\cosh\beta J)^4 (1 + t^4) = 16(\cosh\beta J)^4 (1 + 0,0625) = 17(\cosh\beta J)^4.$$
Para dois vértices opostos $u, v$ no ciclo de comprimento 4 (distância 2), os subgrafos com grau ímpar APENAS em $\{u, v\}$ são os dois caminhos de comprimento 2 ao redor do quadrado, logo a correlação de dois pontos exata é
$$\langle \sigma_u \sigma_v \rangle = \frac{2t^2}{1 + t^4} = \frac{2(0,25)}{1,0625} = \frac{0,5}{1,0625} = \frac{8}{17} \approx 0,4706.$$
Verificando a condição de Kotecky-Preiss para o gás de monômeros com exclusão mútua em $\mathbb{Z}^d$ (coordenação $z = 2d$, cada monômero incompatível consigo mesmo e com $2d$ vizinhos, total de $2d+1$ conflitos) com fugacidade $|w|$: escolher $a(\gamma) = a > 0$ exige $(2d+1)|w|e^a \le a$; otimizando em $a = 1$ obtém-se o clássico raio de analiticidade de Dobrushin-Kotecky-Preiss $|w| \le \frac{1}{(2d+1)e}$.

## Contraexemplo

A expansão de aglomerados converge **apenas dentro de seu disco de analiticidade** em torno de $w = 0$ e diverge ao se aproximar de uma singularidade de transição de fase de Lee-Yang ou de exclusão mútua! Para um gás de rede com exclusão mútua em $\mathbb{Z}^2$ ($2d + 1 = 5$), o teorema de Kotecky-Preiss prova convergência para $|w| \le \frac{1}{5e} \approx 0,0736$. Com fugacidade negativa $w = -w_c \approx -0,1193$ (a singularidade de borda de Yang-Lee em $\mathbb{Z}^2$), a função de partição $\Xi_\Lambda(w)$ desenvolve zeros complexos que pinçam o eixo real, de modo que a série de aglomerados para $\ln\Xi_\Lambda$ diverge, ainda que a transição de fase física com fugacidade positiva ocorra muito mais acima, em torno de $w_{\mathrm{phys}} \approx 3,796$!

### Erro comum

Os estudantes frequentemente aplicam a expansão de laços de alta temperatura $\sum_{A \text{ par}} t^{|A|}$ a um modelo de Ising com **campo magnético não nulo** $h \neq 0$ sem adicionar fatores de vértice. Quando $h \neq 0$, $e^{\beta h\sigma_x} = \cosh(\beta h)(1 + \sigma_x\tanh(\beta h))$ permite vértices de **grau ímpar** ponderados por $\tanh(\beta h)$ (monômeros que fecham caminhos abertos), de modo que subgrafos não eulerianos sobrevivem!

## Conceitos relacionados

Esta aula se baseia em Estados de Gibbs de volume infinito e equações DLR. Ela complementa a expansão de baixa temperatura de Peierls e sustenta a teoria construtiva de campos quânticos e a teoria de perturbação rigorosa.
