# Distorção de informação e o efeito chicote

O efeito chicote descreve a amplificação da variabilidade da demanda à medida que os pedidos se deslocam para montante ao longo de uma cadeia de suprimentos. Pequenas flutuações nas vendas no varejo podem produzir flutuações muito maiores nos pedidos de distribuidores, fabricantes e fornecedores. As causas incluem o processamento do sinal de demanda com previsões por média móvel ou suavização exponencial, o agrupamento de pedidos, as promoções de preços e o racionamento ou manipulação durante escassez. Mesmo sem agrupamento, uma política de reposição até um nível-alvo que usa uma previsão suavizada ao longo de um prazo de entrega de vários períodos amplifica a variância.

## Definição e notação

Seja $D_t$ a demanda no período $t$ com variância $\sigma_D^2$ e seja $q_t$ os pedidos realizados por um estágio. A razão do efeito chicote é
$$\frac{\operatorname{Var}(q_t)}{\operatorname{Var}(D_t)}.$$
Sob um processo de demanda estacionário e uma política de reposição até um nível-alvo cuja previsão é uma média móvel das últimas $p$ observações, com prazo de entrega de reposição de $L$ períodos, a fórmula de Chen fornece
$$\frac{\operatorname{Var}(q)}{\operatorname{Var}(D)} = 1 + \frac{2L}{p} + \frac{2L^2}{p^2}.$$
Para a suavização exponencial com parâmetro de suavização $\alpha \in (0,1]$, as previsões atualizadas satisfazem
$$F_t = \alpha D_t + (1-\alpha) F_{t-1},$$
em que $t$ indexa o período atual e $F_{t-1}$ é a previsão anterior. Se a variância dos pedidos for calculada a partir da variância da demanda $v$, então $\operatorname{Var}(q) = v(1 + 2L/p + 2L^2/p^2)$.

## Hipóteses e dedução

A fórmula de amplificação por média móvel pressupõe demanda estacionária e independente, uma política de reposição até um nível-alvo que fixa os pedidos na previsão da demanda ao longo do prazo de entrega mais um estoque de segurança constante, uma média móvel de $p$ períodos e um prazo de entrega determinístico $L$. Ela ignora restrições de capacidade, agrupamento e promoções, de modo que é um modelo de limite inferior para a amplificação decorrente unicamente da previsão e do prazo de entrega. A suavização exponencial pressupõe uma constante de suavização fixa e demanda estacionária sem tendência ou sazonalidade.

A amplificação surge porque o nível-alvo de reposição é recalculado a partir da previsão a cada período. Com uma média móvel de comprimento $p$, um único choque de demanda afeta a previsão por $p$ períodos. Durante o prazo de entrega $L$, o pedido também deve cobrir a demanda esperada ao longo de $L$ períodos futuros, de modo que o choque influencia tanto a previsão atualizada quanto a cobertura do pipeline. Calcular a variância da combinação linear móvel resultante das demandas passadas fornece os coeficientes: cada observação passada entra no pedido com peso $1/p$ para as atualizações de previsão e peso adicional para a reposição do prazo de entrega, e a soma dos coeficientes ao quadrado fornece a fórmula. Quando $p \to \infty$ (suavização intensa) ou $L \to 0$, a razão tende a 1 e a amplificação desaparece. À medida que $L$ cresce, tanto o termo linear quanto o quadrático aumentam a razão.

A suavização exponencial substitui os pesos uniformes da média móvel por pesos que decaem geometricamente. A equação de atualização é uma média ponderada da demanda atual e da previsão anterior, de modo que um choque de demanda se dissipa gradualmente. As atualizações de previsão alimentam os pedidos imediatamente, o que é um canal do efeito chicote; o agrupamento de pedidos e a compra antecipada motivada por preços acrescentam variância adicional não capturada apenas pela suavização.

## Algoritmo e exemplo resolvido

Para avaliar a amplificação do efeito chicote sob previsão por média móvel, identifique $p$ e $L$, calcule a razão $1 + 2L/p + 2L^2/p^2$ e multiplique a variância da demanda por essa razão para obter a variância dos pedidos. Para atualizar uma previsão por suavização exponencial, aplique a média ponderada da demanda atual e da previsão anterior. Para reduzir o efeito, encurte o prazo de entrega $L$, suavize com menos intensidade quando o ruído for alto, compartilhe informações de demanda no ponto de venda e elimine o agrupamento e as promoções.

Exemplo resolvido. Um varejista usa uma previsão por média móvel de $p = 6$ períodos com prazo de entrega de $L = 3$ períodos. A razão de amplificação da variância é
$$1 + \frac{2(3)}{6} + \frac{2(3)^2}{6^2} = 1 + 1 + \frac{18}{36} = 2,50.$$
Se a variância da demanda é $v = 50$, a variância dos pedidos é $50 \times 2,50 = 125$.

Para a suavização exponencial, suponha que o parâmetro de suavização seja 20 por cento, a demanda atual seja 120 unidades e a previsão anterior fosse 100 unidades. A previsão atualizada é
$$F_t = 0,20 \times 120 + 0,80 \times 100 = 24 + 80 = 104 \text{ unidades}.$$

## Contraexemplo

A fórmula não é uma lei universal para toda cadeia de suprimentos. Se um fabricante usa estoque gerenciado pelo fornecedor com acesso direto aos dados de ponto de venda do varejo e produz segundo um cronograma nivelado, os pedidos podem ter variância próxima da variância da demanda mesmo quando $L$ é longo, porque a distorção de informação é eliminada. Por outro lado, uma cadeia de suprimentos sem distorção de previsão ainda pode exibir efeito chicote se os clientes agruparem pedidos no fim do mês ou comprarem antecipadamente durante promoções de preços. A fórmula da média móvel modela apenas o canal de processamento do sinal de demanda.

Um segundo contraexemplo à intuição ingênua de suavização é tratar a razão de variâncias como razão de desvios padrão. Uma razão de 2,25 significa que a variância mais que dobra, enquanto o desvio padrão aumenta apenas por um fator $\sqrt{2,25} = 1,5$. Comparar desvios padrão diretamente subestima a explosão da variância.

## Erros comuns

Os estudantes frequentemente trocam $p$ e $L$ na fórmula, tratando a janela de média como prazo de entrega. O prazo de entrega $L$ multiplica a cobertura do pipeline e aparece tanto no termo linear quanto no quadrático, enquanto $p$ é o número de períodos calculados na média. Outro erro calcula $\operatorname{Var}(q) = \sigma_D \times \text{razão}$ usando o desvio padrão em vez da variância.

Na suavização exponencial, um erro comum é escrever $F_t = (1-\alpha)D_t + \alpha F_{t-1}$, o que inverte os pesos. Com $\alpha$ próximo de um, a previsão deve responder fortemente à demanda atual, de modo que a demanda atual recebe peso $\alpha$. Por fim, supor que a fórmula do efeito chicote captura promoções e agrupamento superestima o quanto a suavização da previsão, por si só, explica.

## Conceitos relacionados

O efeito chicote conecta a previsão e a reposição por estoque-base às cadeias de suprimentos de múltiplos níveis. Ele se apoia na variância de combinações lineares de variáveis aleatórias e nas políticas de reposição até um nível-alvo, e motiva o compartilhamento de informações, a redução do prazo de entrega e o estoque gerenciado pelo fornecedor no projeto de cadeias de suprimentos.
