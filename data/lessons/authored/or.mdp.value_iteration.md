# Iteração de valor e cotas de erro por contração

A iteração de valor calcula a função de valor ótima de um processo de decisão de Markov com desconto aplicando repetidamente o operador de otimalidade de Bellman. Como o operador é uma contração na norma do supremo com módulo $\beta$, cada iteração reduz geometricamente o erro por um fator $\beta$ no sentido do ponto fixo. As cotas de contração quantificam quantas iterações são necessárias para garantir uma precisão desejada sem conhecer o valor ótimo.

## Definição e notação

Seja $T$ o operador de otimalidade de Bellman para um MDP com desconto e fator de desconto $\beta \in [0,1)$. A iteração de valor parte de uma função de valor inicial limitada $V_0$ e define
$$V_{k+1} = T V_k, \qquad k = 0,1,2,\dots$$
Se $d = \|V_0 - V^*\|_\infty$ é o erro inicial desconhecido na norma do supremo, então após $k$ iterações
$$\|V_k - V^*\|_\infty \le \beta^k \|V_0 - V^*\|_\infty = \beta^k d.$$
Se, em vez disso, o resíduo inicial de Bellman for conhecido, $\delta = \|T V_0 - V_0\|_\infty$, então
$$\|V_k - V^*\|_\infty \le \frac{\beta^k}{1-\beta}\delta.$$
Para quaisquer duas funções de valor $U$ e $W$, $\|TU - TW\|_\infty \le \beta \|U - W\|_\infty$.

Para garantir erro de no máximo $\epsilon > 0$ usando a cota do resíduo, basta escolher o menor inteiro $k$ que satisfaça
$$\frac{\beta^k}{1-\beta}\delta \le \epsilon, \qquad k \ge \frac{\ln(\epsilon(1-\beta)/\delta)}{\ln \beta},$$
com arredondamento para cima, pois $k$ é inteiro e $\ln \beta < 0$ inverte o sentido da desigualdade com cuidado.

## Hipóteses e dedução

As cotas pressupõem um MDP com desconto, com estados e ações finitos, recompensas limitadas e $0 \le \beta < 1$. Pressupõem também retropropagações de Bellman exatas, sem aproximação. A cota do resíduo exige conhecer $\delta = \|TV_0 - V_0\|_\infty$, que pode ser calculado a partir de $V_0$; a cota direta usando $d$ exige conhecer $V^*$ ou uma cota superior para ele.

A desigualdade de contração decorre da desigualdade do máximo e da desigualdade triangular aplicadas a misturas de probabilidades:
$$\|TU - TW\|_\infty = \max_s \left|\max_a [r(s,a)+\beta \sum P U] - \max_a [r(s,a)+\beta \sum P W]\right| \le \beta \max_s |U(s)-W(s)|.$$
Por indução, $\|V_k - V^*\|_\infty = \|T^k V_0 - T^k V^*\|_\infty \le \beta^k \|V_0 - V^*\|_\infty$.

Para deduzir a cota do resíduo, escreva $V_0 - V^* = (V_0 - TV_0) + (TV_0 - TV^*) = (V_0 - TV_0) + T(V_0 - V^*)$ porque $TV^* = V^*$. Tomando normas do supremo, obtém-se
$$\|V_0 - V^*\|_\infty \le \delta + \beta \|V_0 - V^*\|_\infty,$$
logo $\|V_0 - V^*\|_\infty \le \delta/(1-\beta)$. Aplicando então a cota de contração $\beta^k$, obtém-se $\|V_k - V^*\|_\infty \le \beta^k \delta/(1-\beta)$. Tomando logaritmos de $\beta^k \delta/(1-\beta) \le \epsilon$, chega-se à fórmula do número de iterações; como $\ln \beta < 0$, o sentido da desigualdade se inverte ao dividir, e o menor inteiro válido é o teto da razão resultante.

## Algoritmo e exemplo resolvido

Inicialize $V_0$, calcule o resíduo $\delta = \|TV_0 - V_0\|_\infty$ e escolha uma tolerância de parada $\epsilon$. Calcule o número de iterações necessário a partir da cota logarítmica ou itere e monitore a cota de contração $\beta^k \delta/(1-\beta)$. A cada passo, forme $V_{k+1}(s) = \max_a [r(s,a) + \beta \sum_{s'}P(s'|s,a)V_k(s')]$ para cada estado, usando simultaneamente os valores antigos. Pare quando a cota certificada for no máximo $\epsilon$ e extraia uma política gulosa a partir de $V_k$.

Exemplo resolvido. Suponha que o fator de desconto seja $\beta = 0.8$, o resíduo inicial seja $\delta = 10$ e $k = 5$ iterações tenham sido concluídas. A cota de erro certificada é
$$\frac{\beta^k}{1-\beta}\delta = \frac{0.8^5}{0.2} \times 10 = \frac{0.32768}{0.2} \times 10 = 16.3840.$$

Se duas funções de valor iniciais diferem em no máximo $D = 50$, após $k = 3$ aplicações de Bellman com $\beta = 0.8$, a diferença entre elas é no máximo
$$\beta^3 D = 0.512 \times 50 = 25.6000.$$

Para o número de iterações, sejam $\delta = 10$, $\beta = 0.8$ e alvo $\epsilon = 0.001$. Então
$$\frac{\epsilon(1-\beta)}{\delta} = \frac{0.001 \times 0.2}{10} = 0.00002,$$
e
$$k = \left\lceil \frac{\ln(0.00002)}{\ln(0.8)} \right\rceil = \left\lceil \frac{-10.8198}{-0.2231} \right\rceil = \lceil 48.49 \rceil = 49.$$

## Contraexemplo

A cota de erro por contração é inválida se $\beta \ge 1$ ou se as recompensas forem ilimitadas sem uma condição de crescimento. Com $\beta = 1$, $\|TU-TW\|_\infty \le \|U-W\|_\infty$ é apenas não expansiva, não uma contração, e a iteração de valor pode não convergir para um ponto fixo único. Com $\beta > 1$ sobre uma recompensa crescente, os valores podem divergir.

Um contraexemplo mais sutil é usar a diferença entre iteradas sucessivas $\|V_{k+1}-V_k\|_\infty$ como se ela fosse igual ao erro verdadeiro. Essa diferença equivale a cerca de $(1-\beta)$ vezes o erro restante no pior caso, de modo que parar quando a diferença entre iteradas sucessivas fica abaixo de $\epsilon$ pode deixar o erro verdadeiro tão grande quanto $\epsilon/(1-\beta)$. Perto de $\beta = 0.99$, o erro verdadeiro pode ser cem vezes maior que a variação usada como critério de parada. A cota do resíduo deve dividir por $1-\beta$ para ser conservadora.

## Erros comuns

Um erro frequente é esquecer o denominador $(1-\beta)$ na cota do resíduo e reportar $\beta^k \delta$ como cota de erro. Outro erro é arredondar o número logarítmico de iterações para baixo em vez de tomar o teto, parando uma iteração cedo demais. Como $\ln \beta$ é negativo, a álgebra com sinais de desigualdade deve ser tratada com cuidado; testar diretamente o inteiro $k$ resultante avaliando $\beta^k \delta/(1-\beta) \le \epsilon$ evita erros de sinal.

Os estudantes também atualizam um estado por vez e usam imediatamente o valor atualizado para outros estados dentro da mesma iteração, o que transforma o algoritmo em iteração assíncrona de Gauss-Seidel e invalida a fórmula padrão do número de iterações por contração, a menos que seja analisada separadamente. Por fim, extrair uma política de uma iterada inicial antes que $\epsilon$ seja pequeno pode produzir uma política subótima mesmo quando os valores parecem próximos.

## Conceitos relacionados

A iteração de valor é a iteração de ponto fixo direta para MDPs com desconto e baseia-se no operador de Bellman e no teorema da contração. A iteração de política resolve a mesma equação de otimalidade por meio de sistemas lineares e melhoria gulosa, enquanto a formulação por PL codifica o ponto fixo como um programa. A programação dinâmica aproximada substitui as retropropagações exatas por aproximações amostradas ou projetadas.
