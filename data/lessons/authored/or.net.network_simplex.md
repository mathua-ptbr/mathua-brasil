# Bases de árvore geradora e network simplex

O network simplex adapta o método simplex primal ao fluxo de custo mínimo restringindo cada base a uma árvore geradora do grafo subjacente. Como uma árvore geradora em $n$ nós tem exatamente $n-1$ arcos, as equações da base se triangularizam e os potenciais dos nós podem ser calculados com uma única travessia. Os custos reduzidos dos arcos não básicos então certificam a otimalidade ou selecionam um arco entrante cujo ciclo fundamental produz um passo de teste de razão.

## Definição e notação

Seja $G = (V, A)$ uma rede direcionada conexa com $n = |V|$ nós e $m = |A|$ arcos. Uma base $B \subset A$ é uma árvore geradora: ela é acíclica e conecta todos os $n$ nós, logo $|B| = n - 1$. Os $m - n + 1$ arcos restantes são não básicos e ficam em seu limite inferior 0 ou em seu limite superior $u_{ij}$. Um fluxo básico $x_B$ é determinado de forma única pelos balanços dos nós depois que os arcos não básicos são fixados nos limites.

Para uma base $B$, os potenciais dos nós $\pi_i$ satisfazem $\pi_i - \pi_j = c_{ij}$ ao longo de cada arco básico $(i,j)$ ou a convenção equivalente $\pi_j - \pi_i = c_{ij}$. O custo reduzido de um arco é
$$\bar c_{ij} = c_{ij} + \pi_i - \pi_j,$$
com a convenção de sinal de que, para um arco básico, $\bar c_{ij} = 0$. Um arco não básico em seu limite inferior com $\bar c_{ij} < 0$ pode diminuir o custo ao entrar na base. Um arco não básico em seu limite superior com $\bar c_{ij} > 0$ também pode diminuir o custo ao reduzir seu fluxo.

## Hipóteses e dedução

O método pressupõe um fluxo viável e limitado, uma rede de suporte conexa e ausência de degenerescência, a menos que sejam adicionadas regras anticiclagem. Se a rede tiver vários componentes conexos, são necessários um nó raiz artificial ou bases simplex separadas. Os custos podem ser negativos, mas capacidades finitas mantêm o objetivo limitado.

Dado um arco entrante não básico $e = (p,q)$, adicionar $e$ à árvore $B$ cria um ciclo único. Enviar $\theta$ unidades ao longo desse ciclo na direção de melhoria altera cada arco do ciclo em $\theta$ com um sinal. A variação de custo por unidade é exatamente o custo reduzido $\bar c_{e}$, porque os arcos básicos têm custo reduzido nulo e os potenciais telescopam ao longo do ciclo:
$$\Delta \text{cost} = \theta \sum_{\text{cycle}} c_{ij} s_{ij} = \theta \bar c_e.$$
O teste de razão limita $\theta$ pelo primeiro arco do ciclo cujo limite inferior ou superior é atingido. Esse arco sai da árvore e a base atualizada continua sendo uma árvore geradora. A prova de otimalidade espelha a dualidade da PL: se todo arco não básico satisfaz $\bar c_{ij} \ge 0$ no limite inferior e $\bar c_{ij} \le 0$ no limite superior, nenhum ciclo viável tem custo negativo, logo o fluxo atual é ótimo.

## Algoritmo e exemplo resolvido

A inicialização exige uma base de árvore geradora viável, frequentemente encontrada por um método de arco artificial de fase um ou por um fluxo básico viável conhecido. Cada iteração executa quatro passos: calcular os potenciais dos nós a partir da árvore, varrer os arcos não básicos em busca de um custo reduzido violador, selecionar um arco entrante e então realizar o teste de razão do ciclo para escolher o arco que sai e atualizar os fluxos.

Exemplo resolvido. Uma rede conexa tem $n = 5$ nós e $m = 9$ arcos. Uma base de árvore geradora tem, portanto, $5 - 1 = 4$ arcos na árvore e $9 - 4 = 5$ arcos não básicos. Suponha que 2 dos arcos não básicos estejam atualmente fixados em seus limites superiores. Então $5 - 2 = 3$ arcos não básicos permanecem nos limites inferiores. Para um pivô da base, suponha que deslocar um fluxo de $\theta = 4$ unidades ao longo do ciclo fundamental tenha custo do arco entrante $c_{\text{enter}} = 9$ e custo do arco reverso que sai $c_{\text{leave}} = 5$. A variação do objetivo é
$$\Delta = \theta(c_{\text{enter}} - c_{\text{leave}}) = 4(9 - 5) = 16.$$
Como o pivô foi escolhido como de melhoria, um valor negativo indicaria uma redução de custo, enquanto o valor positivo aqui reflete a orientação de custo declarada.

## Contraexemplo

Uma base de árvore geradora exige que os arcos da base conectem todos os nós. Se o grafo for desconexo, não existe árvore geradora e a base tem menos de $n-1$ arcos, de modo que as equações dos potenciais não determinam unicamente todos os $n$ potenciais. Outra falha é tratar um conjunto arbitrário de $n-1$ arcos como base quando esses arcos contêm um ciclo e deixam um nó isolado: a submatriz resultante é singular, logo os fluxos básicos e os potenciais não estão bem definidos.

A degenerescência é uma falha mais sutil do pivoteamento ingênuo. Quando o teste de razão fornece $\theta = 0$, a base muda, mas o fluxo e o objetivo não. Sem uma regra de Bland ou uma perturbação lexicográfica, a mesma base degenerada pode recorrer, criando ciclagem, ainda que o método simplex termine em aritmética exata sob uma regra anticiclagem válida.

## Erros comuns

Os estudantes frequentemente contam os arcos não básicos como $m - n$ em vez de $m - (n - 1) = m - n + 1$. O que falta é a distinção entre uma árvore em $n$ nós e uma árvore em $n-1$ nós.

Um segundo erro inverte o sinal do custo reduzido ou usa o custo direto do arco que sai em vez da direção reversa. Sempre deduza o custo do ciclo diretamente da direção em que o fluxo se move e depois compare com $c_{uv} + \pi_u - \pi_v$. Um terceiro erro atualiza os fluxos da árvore sem preservar a conservação de fluxo nos nós do ciclo.

## Conceitos relacionados

O network simplex especializa o pivô do simplex à estrutura de rede. Ele se baseia diretamente no fluxo de custo mínimo e na total unimodularidade e fornece um motor eficiente para modelos de transporte e designação. A degenerescência e as regras anticiclagem o conectam aos métodos simplex gerais de programação linear.
