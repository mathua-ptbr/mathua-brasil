# Importância de Birnbaum e análise de árvore de falhas

A importância de Birnbaum mede o quanto a confiabilidade do sistema muda quando a confiabilidade de um componente muda, mantendo-se fixas as confiabilidades de todos os outros componentes. É a derivada parcial da confiabilidade do sistema em relação à confiabilidade de um componente e é igual à probabilidade de que o componente seja pivotal: o sistema funciona se o componente funciona e falha se ele falha. A importância orienta o diagnóstico por árvore de falhas, as prioridades de manutenção e a alocação de redundância.

## Definição e notação

Para um sistema coerente com confiabilidades de componentes $p_1, \dots, p_n$ e confiabilidade do sistema $R(p_1, \dots, p_n)$, a importância de Birnbaum do componente $i$ é
$$I_B(i) = \frac{\partial R}{\partial p_i} = R(p_i = 1) - R(p_i = 0).$$
A igualdade com a diferença decorre do fato de que a confiabilidade é multilinear em cada $p_i$ quando os estados dos componentes são independentes e binários: fixando os estados dos outros componentes, $R$ é afim em $p_i$.

Para um sistema em série, o sistema funciona somente se o componente $i$ funciona e todos os outros componentes funcionam, logo
$$I_B(i) = \prod_{j \ne i} p_j.$$
Para um sistema em paralelo, o componente $i$ é pivotal apenas quando todos os outros componentes falham, logo
$$I_B(i) = \prod_{j \ne i} (1 - p_j).$$
Para um sistema de votação 2-de-3 com confiabilidade idêntica $p$ dos componentes, a confiabilidade do sistema é
$$R(p) = 3p^2 - 2p^3, \qquad \frac{\partial R}{\partial p_i} = 6p(1-p).$$
O dual da árvore de falhas usa portas OR para a lógica de falha em paralelo e portas AND para a lógica de falha em série. Se um evento topo é a união de eventos básicos de falha independentes com probabilidades $q_j = 1-p_j$, a probabilidade do evento topo pode ser calculada por inclusão-exclusão ou por redução da árvore de falhas.

## Hipóteses e dedução

A importância de Birnbaum pressupõe um sistema coerente com componentes binários independentes, tempo de missão fixo e confiabilidades de componentes $p_i$ que podem ser perturbadas enquanto as demais permanecem fixas. Pressupõe que a função de estrutura do sistema não muda quando a confiabilidade de um componente muda. Não pressupõe que os componentes sejam idênticos, a menos que uma fórmula use um $p$ comum. Em uma árvore de falhas, supõe-se que as portas representem lógica booleana sobre eventos básicos independentes, a menos que dependências de causa comum sejam explicitamente modeladas.

Como $R(p)$ é multilinear em cada coordenada sob independência, escreva-a como $R(p) = p_i R_i(1) + (1-p_i) R_i(0)$, em que $R_i(1)$ é a confiabilidade do sistema com o componente $i$ forçado a funcionar e os demais componentes aleatórios, e $R_i(0)$ é a confiabilidade com o componente $i$ forçado a falhar. Derivando em relação a $p_i$, obtém-se $I_B(i) = R_i(1) - R_i(0)$. Essa é também a probabilidade de que o componente seja crítico, ou seja, de que os outros componentes estejam em uma configuração na qual inverter o componente $i$ inverte o estado do sistema.

Para um sistema em série, forçar o componente $i$ a falhar força a falha do sistema, logo $R_i(0)=0$, enquanto forçá-lo a funcionar deixa a confiabilidade dos componentes restantes em série igual a $\prod_{j \ne i}p_j$, o que dá a fórmula do produto. Para um sistema em paralelo, forçar o componente $i$ a funcionar faz o sistema funcionar, logo $R_i(1)=1$, enquanto forçá-lo a falhar deixa o sistema funcionando apenas se outro componente funcionar, com probabilidade $1 - \prod_{j \ne i}(1-p_j)$, de modo que a diferença é igual a $\prod_{j \ne i}(1-p_j)$. Para 2-de-3, a confiabilidade $3p^2-2p^3$ vem de exatamente dois ou três componentes funcionando; derivando, obtém-se $6p-6p^2 = 6p(1-p)$, que atinge o máximo 1,5 em $p=0,5$.

## Algoritmo e exemplo resolvido

Para uma função de estrutura, derive o polinômio de confiabilidade ou force o componente $i$ a funcionar e a falhar e subtraia as duas confiabilidades. Para a análise de árvore de falhas, traduza portas OR em uniões e portas AND em interseções, calcule os conjuntos de corte mínimos e então avalie a probabilidade por inclusão-exclusão ou decomposição disjunta. Ordene os componentes por $I_B$ para priorizar melhorias de confiabilidade; o componente com maior importância produz maior ganho de confiabilidade sistêmica por unidade de aumento em sua confiabilidade.

Exemplo resolvido. Em um sistema em série de três componentes, suponha que os outros dois componentes tenham confiabilidades de 90 e 80 por cento. A importância de Birnbaum do componente restante é
<!-- verify: I_B is defined by the surrounding importance formula; manual arithmetic gives 0.72 -->
$$I_B = \frac{90}{100} \times \frac{80}{100} = 0,7200.$$
Aumentar a confiabilidade desse componente em 0,01 aumenta a confiabilidade do sistema em cerca de 0,0072.

Em um sistema em paralelo de três componentes com as outras duas confiabilidades de 90 e 80 por cento, suas probabilidades de falha são 0,10 e 0,20, logo
<!-- verify: I_B is defined by the surrounding importance formula; manual arithmetic gives 0.02 -->
$$I_B = 0,10 \times 0,20 = 0,0200.$$
Em um sistema em paralelo, um componente importa mais quando os outros são pouco confiáveis.

Para um sistema 2-de-3 com confiabilidade de componente $p = 70$ por cento,
$$I_B = 6p(1-p) = 6 \times 0,70 \times 0,30 = 1,2600.$$
A importância pode exceder um: em $p = 0,5$ o valor é 1,5, de modo que a importância de Birnbaum é uma derivada de sensibilidade, e não uma probabilidade limitada por um.

## Contraexemplo

Tratar a importância de Birnbaum como uma probabilidade restrita a $[0,1]$ leva a erro em sistemas redundantes. Em $p=0,5$ em um sistema de votação 2-de-3, a derivada é 1,5. Um pequeno aumento $\Delta p$ na probabilidade do componente aumenta a confiabilidade do sistema em aproximadamente $1,5\Delta p$, o que é possível porque a melhoria de um componente pode inverter o estado do sistema em múltiplas combinações dos outros componentes.

Um segundo contraexemplo é comparar a importância entre componentes quando as confiabilidades dependem do mesmo orçamento de melhoria, mas a confiabilidade do sistema não é multilinear porque os componentes são dependentes. Com falhas de causa comum, forçar um componente a funcionar pode também fornecer informação sobre os outros; a diferença $R(1)-R(0)$ e a fórmula da derivada parcial deixam de capturar a sensibilidade causal, e a importância estrutural isolada pode induzir a decisões de manutenção equivocadas.

## Erros comuns

Os estudantes frequentemente confundem a importância de Birnbaum com a confiabilidade do próprio componente $p_i$ ou com a probabilidade de criticalidade incluindo a probabilidade de falha do componente. A importância de Birnbaum é a probabilidade condicional de pivotalidade $R(1)-R(0)$ mantendo as outras confiabilidades fixas, enquanto a probabilidade de que o componente seja crítico e de fato falhe também multiplica por $(1-p_i)$.

Outro erro é inverter as fórmulas de série e paralelo, atribuindo o produto das confiabilidades a sistemas em paralelo. Em série, aumentar um componente importa na proporção da confiabilidade dos outros; em paralelo, importa na proporção da probabilidade de falha dos outros. Os estudantes também tratam a importância como se ordenasse os componentes independentemente do estado do sistema; a importância muda conforme as confiabilidades dos componentes mudam, pois depende dos outros $p_j$.

## Conceitos relacionados

A importância de Birnbaum baseia-se em funções de estrutura coerentes e deriva os polinômios de confiabilidade em série, em paralelo e $k$-de-$n$. Ela se conecta à análise de árvore de falhas por meio dos conjuntos de corte mínimos e à priorização de manutenção e à alocação de redundância na engenharia de confiabilidade.
