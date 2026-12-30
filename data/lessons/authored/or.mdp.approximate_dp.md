# Programação dinâmica aproximada e maldição da dimensionalidade

A programação dinâmica exata enumera todos os estados e ações, mas o número de estados cresce exponencialmente com o número de variáveis de estado, fenômeno chamado de maldição da dimensionalidade. A programação dinâmica aproximada substitui tabelas de valor exatas ou esperanças por aproximações compactas de funções e estimativas amostradas. Aproximações por funções de base lineares, agregação de estados e avaliação por Monte Carlo tornam grandes programas dinâmicos tratáveis, ao mesmo tempo que introduzem erro de aproximação e de amostragem que precisa ser controlado.

## Definição e notação

A maldição da dimensionalidade aparece quando $k$ variáveis de estado assumem cada uma $m$ valores possíveis: o espaço de estados conjunto contém
$$m^k$$
estados. Para uma função de valor tabular, esse é o número de entradas a armazenar e atualizar. Uma aproximação linear da função de valor representa o valor como
$$V_\theta(s) = \sum_{i=1}^{d} \theta_i \phi_i(s) = \theta^\top \phi(s),$$
onde $\phi_1,\dots,\phi_d$ são funções de base e $\theta \in \mathbb{R}^d$ são pesos ajustados. Se as funções de base forem todos os monômios em $n$ variáveis de estado de grau total no máximo $d$, o número de funções de base é igual à contagem de estrelas e barras
$$\binom{n+d}{d}.$$
A qualidade da aproximação pode ser resumida por um erro ponderado na norma do supremo $\|V - \hat V\|$, enquanto estimativas amostradas de valor têm erro padrão
$$\mathrm{SE} = \frac{s}{\sqrt{M}},$$
onde $s$ é o desvio padrão amostral das amostras individuais e $M$ é o número de amostras independentes usadas na média.

## Hipóteses e dedução

A aproximação linear supõe que a função de valor esteja próxima do espaço gerado pelas funções de base escolhidas sobre os estados visitados sob as políticas relevantes. Supõe que as características possam ser calculadas a baixo custo e que os pesos possam ser ajustados por regressão, atualizações de diferença temporal ou mínimos quadrados. As atualizações amostradas supõem que as amostras sejam independentes ou tenham estrutura de correlação conhecida, que as recompensas sejam integráveis com variância finita e que a simulação possa gerar transições a partir do modelo. Garantias exatas de erro tipicamente exigem recompensas limitadas, problemas com desconto e erro de aproximação limitado em cada passo de Bellman.

A contagem do espaço de estados $m^k$ decorre do princípio multiplicativo: cada uma das $k$ coordenadas tem $m$ escolhas independentes, então as tuplas ordenadas de estados somam $m^k$. Adicionar uma única dimensão de estado multiplica o tamanho da tabela por $m$, e é por isso que tabelas exatas se tornam inviáveis para modelos de alta dimensão de inventário, roteamento ou alocação de recursos.

A contagem da base monomial decorre de estrelas e barras. Um monômio tem a forma $x_1^{e_1} x_2^{e_2} \cdots x_n^{e_n}$ com expoentes inteiros não negativos satisfazendo $e_1 + \dots + e_n \le d$. Introduzindo uma variável de folga, converte-se a desigualdade em $e_1 + \dots + e_n + e_{\text{slack}} = d$ com $n+1$ inteiros não negativos somando $d$. O número de soluções é $\binom{d + n}{n} = \binom{n+d}{d}$.

Para iteração de valor com uma representação aproximada, cada atualização aplica o operador de Bellman e então projeta o resultado de volta sobre o espaço gerado pela base. Mesmo que o erro de aproximação em um passo seja no máximo $\epsilon$, o erro no ponto fixo com desconto pode amplificar-se para $\epsilon/(1-\beta)$, porque atualizações repetidas de Bellman acumulam erro de aproximação ao longo do tempo. Com estimação por Monte Carlo, a média de $M$ amostras independentes não viesadas tem desvio padrão $s/\sqrt{M}$, então a variância diminui como $1/M$ enquanto o erro padrão diminui como $1/\sqrt{M}$, exigindo quadruplicar as amostras para reduzir o erro pela metade.

## Algoritmo e exemplo resolvido

Escolha um mapa compacto de características ou um esquema de agregação. Inicialize os pesos $\theta$. Repetidamente, amostre estados ou trajetórias, calcule alvos de Bellman usando os pesos atuais e transições amostradas, ajuste os pesos minimizando o erro quadrático ou aplicando atualizações de gradiente estocástico e monitore o resíduo de Bellman projetado e o erro de validação. Para avaliação por Monte Carlo de uma política fixa, gere $M$ trajetórias ou amostras independentes, calcule a média amostral e o desvio padrão amostral $s$ e reporte a estimativa com incerteza $s/\sqrt{M}$.

Exemplo resolvido. Um modelo de programação dinâmica aproximada discretiza $k = 6$ variáveis de estado, cada uma assumindo $m = 5$ valores possíveis. O tamanho exato do espaço de estados é
$$5^6 = 15{,}625 \text{ estados}.$$
Mesmo uma grade modesta com $k = 10$ variáveis e $m = 5$ teria $5^{10} = 9{,}765{,}625$ estados, mostrando o crescimento exponencial.

Para funções de base monomiais em $n = 4$ variáveis de estado de grau total no máximo $d = 2$, o número de funções de base é
$$\binom{4+2}{2} = \binom{6}{2} = 15.$$
Isso inclui o termo constante, termos lineares $x_i$, termos quadráticos $x_i^2$ e termos cruzados $x_i x_j$.

Para uma estimativa de valor por Monte Carlo usando $M = 100$ amostras independentes com desvio padrão amostral $s = 20$, o erro padrão é
$$\mathrm{SE} = \frac{20}{\sqrt{100}} = \frac{20}{10} = 2{,}000.$$

## Contraexemplo

A maldição da dimensionalidade pode tornar uma tabela de estados impossível mesmo quando o modelo subjacente tem pouquíssimas variáveis de decisão. Se cada uma de 20 variáveis binárias define uma coordenada de estado, a tabela completa tem $2^{20} \approx 10^6$ estados; com 40 variáveis, tem $2^{40} \approx 1{,}1 \times 10^{12}$ estados e não pode ser armazenada. A programação dinâmica aproximada é necessária, mas uma base linear fixa de baixa dimensão não consegue representar funções de valor arbitrárias em um espaço assim sem potencialmente grande erro de aproximação; o número de características precisa crescer ou a estrutura precisa ser explorada.

Um segundo contraexemplo é tratar uma média de Monte Carlo como exata ou usar amostras de simulação correlacionadas como se fossem independentes. Se as amostras são positivamente correlacionadas por usarem o mesmo fluxo aleatório ou o mesmo aquecimento de fila comum, o erro padrão ingênuo $s/\sqrt{M}$ subestima o erro verdadeiro e os intervalos de confiança ficam estreitos demais. De modo semelhante, se o desvio padrão amostral é infinito (recompensas de cauda pesada com média finita mas variância infinita), a fórmula do erro padrão não vale.

## Erros comuns

Os estudantes frequentemente supõem que o número de funções de base é igual ao número de variáveis de estado ou que características lineares removem automaticamente a maldição da dimensionalidade. A dimensão da base $\binom{n+d}{d}$ cresce polinomialmente em $n$ para grau fixo $d$, o que é muito melhor que o crescimento exponencial, mas a expressividade é limitada e o erro de aproximação pode crescer.

Outro erro comum é confundir variância com erro padrão e reportar $s/M$ ou $s^2/M$ como incerteza; o erro padrão de uma média é $s/\sqrt{M}$. Na iteração de política aproximada, esquecer a amplificação pelo desconto $1/(1-\beta)$ leva a superestimar a precisão. Por fim, otimizar funções de valor substitutas sobre estados amostrados pode sobreajustar aos estados visitados e ter desempenho ruim em partes não visitadas do espaço de estados, a menos que exploração ou regularização sejam incluídas.

## Conceitos relacionados

A programação dinâmica aproximada estende a iteração de valor e a iteração de política para grandes espaços de estados usando aproximação de funções. Ela se apoia em álgebra linear e regressão, amostragem de Monte Carlo e desigualdades de concentração, e conecta-se à otimização por simulação e a métodos de aprendizado por reforço, como o aprendizado por diferença temporal.
