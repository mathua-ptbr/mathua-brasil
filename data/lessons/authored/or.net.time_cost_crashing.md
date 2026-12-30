# Compressão de projeto e tradeoffs de tempo-custo

A compressão de projeto compra cronogramas mais curtos pagando um custo extra para reduzir as durações das atividades. No modelo de compressão linear, cada atividade tem um tempo e um custo normais, juntamente com um tempo e um custo de compressão, e as reduções de duração custam um valor marginal constante por unidade de tempo até um limite. Escolher quais atividades comprimir transforma a redução da duração do projeto em um problema de minimização de custo acoplado à análise do caminho crítico.

## Definição e notação

Para a atividade $a$, seja $n_a$ o tempo normal, $c^N_a$ o custo normal, $t_a$ o tempo de compressão e $c^C_a$ o custo de compressão, com $t_a \le n_a$ e $c^C_a \ge c^N_a$. A compressão máxima é $n_a - t_a$. A inclinação do custo de compressão linear é
$$s_a = \frac{c^C_a - c^N_a}{n_a - t_a}.$$
Se a atividade for comprimida em $x_a$ unidades com $0 \le x_a \le n_a - t_a$, sua duração é $n_a - x_a$ e seu custo direto é $c^N_a + s_a x_a$. A duração do projeto $T(x)$ é o comprimento do caminho mais longo sob as durações comprimidas, e o problema de compressão minimiza o custo total de compressão sujeito a $T(x) \le T_{\text{target}}$.

## Hipóteses e dedução

O modelo linear supõe que custo e duração se trocam ao longo de uma reta entre os pontos normal e de compressão, que os limites de compressão são restrições rígidas e que os custos das atividades são aditivos. Supõe que a precedência permanece fixa e que os recursos são ilimitados. Em uma rede, reduzir a duração de uma atividade que não está em nenhum caminho crítico não encurta o projeto, porque um caminho crítico mais longo ainda determina o makespan.

Para uma cadeia de atividades cujas durações somam o comprimento do projeto, comprimir uma unidade na atividade $a$ encurta a cadeia em uma unidade a um custo marginal $s_a$. Para reduzir a duração total em $R$ unidades com custo mínimo, ordene as atividades por inclinação crescente e use primeiro a capacidade de compressão mais barata disponível, continuando até que $R$ unidades de redução tenham sido compradas. Esse argumento de troca guloso é ótimo para uma única cadeia porque todas as unidades de redução na cadeia são substitutas perfeitas: comprar uma unidade mais cara enquanto existe uma unidade mais barata com capacidade restante pode ser melhorado por uma troca.

Em uma rede geral, o custo marginal de encurtar o projeto em uma unidade é a capacidade do corte mínimo em uma sub-rede de caminho crítico cujas capacidades dos arcos são as inclinações de compressão e cujos limites refletem a margem de compressão restante. Comprimir repetidamente o corte de custo mínimo das atividades críticas produz a curva ótima de tempo-custo. A dedução usa o teorema do fluxo máximo-corte mínimo na sub-rede crítica: qualquer redução da duração do projeto deve encurtar todo caminho atualmente mais longo, então as atividades comprimidas devem intersectar todo caminho crítico, o que é exatamente um corte.

## Algoritmo e exemplo resolvido

A compressão por tentativa e erro pode ser organizada da seguinte forma. Primeiro, calcule os caminhos críticos normais e a duração do projeto. Segundo, identifique as atividades comprimíveis nos caminhos críticos e suas inclinações. Terceiro, escolha a maneira viável mais barata de reduzir a duração em uma unidade, seja uma única atividade crítica, seja um corte de caminhos críticos paralelos. Quarto, atualize as durações, recalcule os caminhos críticos e repita até que o alvo seja atingido ou não reste capacidade de redução.

Exemplo resolvido. Uma atividade tem custo normal 200 e pode ser comprimida em 3 unidades de tempo a um custo de compressão linear de 30 por unidade. Seu custo total após comprimir as 3 unidades completas é
$$200 + 30 \times 3 = 200 + 90 = 290.$$
Para um cálculo de inclinação, suponha que o tempo normal seja 12 a um custo de 100 e o tempo de compressão seja 4 a um custo de 340. A inclinação é
$$s = \frac{340 - 100}{12 - 4} = \frac{240}{8} = 30 \text{ por unidade de tempo}.$$

Para uma cadeia serial com três atividades, a atividade 1 custa 10 por dia e permite 2 dias de compressão, a atividade 2 custa 25 por dia e permite 3 dias de compressão, e a atividade 3 custa 15 por dia e permite 4 dias de compressão. Para encurtar a cadeia em 5 dias, compre os dois dias mais baratos da atividade 1 a 10 por dia e três dias da atividade 3 a 15 por dia. O custo mínimo é
$$2 \times 10 + 3 \times 15 = 20 + 45 = 65.$$

## Contraexemplo

Comprimir a atividade globalmente mais barata em uma rede pode ser desperdício se essa atividade estiver apenas em um caminho não crítico. Suponha que dois caminhos paralelos tenham durações 10 e 6. Comprimir uma atividade no caminho de 6 unidades em 2 dias reduz seu comprimento para 4, mas a duração do projeto permanece 10 porque o outro caminho não mudou. O custo aumenta sem benefício no cronograma.

Uma segunda falha é comprimir uma atividade crítica além do ponto em que um caminho paralelo se torna crítico. Após esse ponto, uma redução adicional no primeiro caminho não reduz a duração do projeto, a menos que o caminho recém-crítico também seja comprimido. Um modelo linear que ignora o recálculo da folga gasta em excesso.

## Erros comuns

Os estudantes frequentemente calculam a inclinação de compressão como $(n_a - t_a)/(c^C_a - c^N_a)$, invertendo custo e tempo. Outro erro é supor que toda atividade comprimível encurta o projeto na quantidade comprimida, ignorando a criticalidade e os caminhos paralelos que se tornam críticos. Um terceiro erro é comprimir além do limite disponível $n_a - t_a$ ou esquecer que a compressão nunca pode tornar a duração negativa.

Em um problema guloso de cadeia, escolher a maior capacidade de compressão em vez da inclinação mais barata pode gastar em excesso. A prova gulosa baseia-se nas inclinações e nas capacidades restantes, não em começar pela maior atividade.

## Conceitos relacionados

A compressão estende o método do caminho crítico ao tratar as durações como variáveis de decisão com custos lineares. Ela se conecta à programação linear porque a curva de tempo-custo pode ser deduzida de uma formulação paramétrica ou dual de fluxo em redes, e alimenta a compressão de cronogramas e o agendamento de projetos com recursos restritos.
