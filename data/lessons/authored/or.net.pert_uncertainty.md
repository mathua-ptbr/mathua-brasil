# Agendamento estocástico de projetos com PERT

O modelo Program Evaluation and Review Technique (PERT) modela durações incertas de atividades com três estimativas pontuais em vez de uma única duração determinística. Cada atividade recebe um tempo otimista, um tempo mais provável e um tempo pessimista. Estes são convertidos em uma média e uma variância, e a média e a variância do caminho crítico alimentam uma aproximação normal para as probabilidades de conclusão do projeto.

## Definição e notação

Para uma atividade com tempo otimista $a$, tempo mais provável $m$ e tempo pessimista $b$, em que $0 \le a \le m \le b$, o PERT define a duração esperada
$$t_e = \frac{a + 4m + b}{6}$$
e a variância da atividade
$$\sigma^2 = \left(\frac{b-a}{6}\right)^2.$$
O intervalo $[a,b]$ é tratado como aproximadamente uma dispersão de seis desvios padrão centrada próxima de $t_e$, com desvio padrão $\sigma = (b-a)/6$. Para um caminho de atividades independentes com durações $D_i$, a média do caminho é $\mu_P = \sum_i t_{e,i}$ e a variância do caminho é $\sigma_P^2 = \sum_i \sigma_i^2$.

## Hipóteses e dedução

O PERT supõe que as durações das atividades são variáveis aleatórias independentes, que as três estimativas são resumos confiáveis de cada distribuição de atividade e que a família do tipo beta é adequadamente resumida por sua média e variância. Para os cálculos de probabilidade, supõe que a duração do caminho é aproximadamente normal, o que é mais razoável quando muitas atividades independentes contribuem e nenhuma atividade isolada domina a variância.

Os pesos da duração esperada vêm de uma distribuição beta em $[a,b]$ cuja moda é $m$. Com parâmetros beta unimodais escolhidos de modo que a média seja igual à média ponderada e a variância corresponda ao intervalo de seis sigmas, a aproximação padrão fornece pesos $1/6$, $4/6$ e $1/6$ sobre $a$, $m$ e $b$. A fórmula da variância decorre de tratar a amplitude $b-a$ como seis desvios padrão.

As variâncias se somam para atividades independentes porque $\operatorname{Var}(\sum D_i) = \sum \operatorname{Var}(D_i)$ sob independência. Os desvios padrão não se somam; somente após somar as variâncias é que se extrai a raiz quadrada para obter o desvio padrão do caminho. Para um tempo-alvo de conclusão $T$, o escore padronizado é
$$z = \frac{T - \mu_P}{\sigma_P},$$
e uma função de distribuição acumulada normal avalia a probabilidade de terminar até $T$.

## Algoritmo e exemplo resolvido

Primeiro, calcule $t_e$ e $\sigma^2$ para cada atividade. Segundo, propague as durações esperadas pela rede para identificar o caminho crítico esperado e sua média $\mu_P$. Terceiro, some as variâncias das atividades nesse caminho, supondo que sejam independentes, para obter $\sigma_P$. Quarto, calcule $z$ para uma data-alvo ou use uma tabela normal para encontrar a probabilidade de conclusão. Como a média verdadeira do projeto pode diferir do caminho mais longo determinístico quando os caminhos têm comprimentos semelhantes, os analistas também inspecionam os caminhos quase críticos.

Exemplo resolvido. Uma atividade tem tempo otimista 2, tempo mais provável 5 e tempo pessimista 14. Sua duração esperada é
$$t_e = \frac{2 + 4(5) + 14}{6} = \frac{36}{6} = 6,$$
e sua variância é $\left((14-2)/6\right)^2 = 2^2 = 4$.

Um caminho contém duas atividades independentes com amplitudes $(2,14)$ e $(4,10)$. Suas variâncias são 4 e $\left((10-4)/6\right)^2 = 1$, então a variância do caminho é $4 + 1 = 5$. Para a primeira atividade, com média 6 e desvio padrão 2, um tempo-alvo $T = 10$ fornece
$$z = \frac{10 - 6}{2} = 2.$$
Sob uma aproximação normal, a probabilidade de terminar dentro de 10 é a área da normal padrão à esquerda de $z = 2$, aproximadamente 0,977.

## Contraexemplo

Somar variâncias ao longo de um caminho que compartilha uma atividade comum com outro caminho conta essa incerteza da atividade duas vezes. Se dois caminhos usam ambos a atividade C e o planejador adiciona as variâncias de ambos os caminhos à variância do máximo dos caminhos, o termo comum é contado duas vezes. A independência entre todos os termos da soma é necessária para a simples adição de variâncias.

Uma segunda falha é aplicar a aproximação normal a um caminho dominado por uma atividade com estimativas muito assimétricas. A distribuição verdadeira é limitada inferiormente por $a$, enquanto uma distribuição normal atribui probabilidade positiva a tempos de conclusão abaixo da soma dos tempos otimistas, o que é fisicamente impossível.

## Erros comuns

Os estudantes frequentemente relatam $(b-a)/6$ como a variância em vez do desvio padrão e esquecem de elevá-lo ao quadrado. Outro erro trata o tempo mais provável $m$ como a média; a média é puxada para o lado pessimista quando $b-a$ é assimétrico, porque $t_e$ pondera $m$ por quatro, mas também inclui $a$ e $b$.

Um terceiro erro é somar desvios padrão em vez de variâncias ao combinar atividades em um caminho. Combinar desvios padrão independentes usa a raiz quadrada da soma dos quadrados. Por fim, as probabilidades dependem da variância do caminho crítico, não apenas do comprimento determinístico do caminho.

## Conceitos relacionados

O PERT estende o método do caminho crítico ao substituir durações determinísticas por médias e variâncias. Ele se baseia na esperança e na variância de variáveis aleatórias independentes e se conecta à compressão de cronograma (project crashing) quando custo e incerteza se contrabalançam e à simulação de Monte Carlo quando as aproximações normais não são confiáveis.
