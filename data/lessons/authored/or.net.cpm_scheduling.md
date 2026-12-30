# Método do caminho crítico e folga das atividades

O método do caminho crítico programa um projeto composto por atividades com restrições de precedência, calculando os tempos mais cedo e mais tarde dos eventos em uma rede de atividades dirigida acíclica. O caminho mais longo do início ao fim do projeto determina a duração mínima possível. As atividades nesse caminho crítico têm folga total nula, enquanto as demais atividades carregam uma folga que mede quanto podem ser atrasadas sem atrasar o projeto.

## Definição e notação

Uma rede de projeto é um grafo dirigido acíclico $G = (V, A)$ cujos nós representam eventos e cujos arcos representam atividades. Cada atividade $a \in A$ tem duração determinística $d_a \ge 0$. As restrições de precedência exigem que uma atividade não possa começar até que todas as atividades predecessoras terminem. Para cada atividade, defina o início mais cedo $ES_a$, o término mais cedo $EF_a = ES_a + d_a$, o término mais tarde $LF_a$, o início mais tarde $LS_a = LF_a - d_a$ e a folga total
$$\text{folga}_a = LS_a - ES_a = LF_a - EF_a.$$
O tempo de conclusão do projeto $T$ é o comprimento do caminho dirigido mais longo do evento de origem ao evento de destino.

## Hipóteses e dedução

O CPM assume durações determinísticas das atividades conhecidas de antemão, relações de precedência formando um grafo dirigido acíclico sem ciclos, recursos ilimitados e sem nivelamento de recursos. Se o grafo contém um ciclo, nenhum cronograma finito satisfaz todas as precedências. Um caminho pode ter muitas atividades ou poucas atividades; a duração determina a criticidade, não a quantidade de atividades.

A passagem direta propaga os tempos mais cedo em ordem topológica:
$$ES_a = \max_{p \in \operatorname{Pred}(a)} EF_p, \qquad EF_a = ES_a + d_a,$$
com $ES_a = 0$ para atividades sem predecessoras. A duração do projeto é $T = \max_{a \in A} EF_a$. A passagem inversa define $LF_a = T$ para as atividades terminais e, caso contrário,
$$LF_a = \min_{s \in \operatorname{Succ}(a)} LS_s.$$
Essas recorrências são válidas porque toda predecessora deve terminar antes que uma atividade possa começar e toda sucessora deve começar depois que a atividade termina.

Por indução ao longo de qualquer caminho, a passagem direta calcula o tempo mais cedo possível de cada evento e a passagem inversa calcula o tempo mais tarde que mantém o projeto em $T$. Uma atividade está em um caminho crítico exatamente quando a folga total é nula. O comprimento do caminho crítico é igual à duração do projeto porque a recorrência direta é a recorrência de programação dinâmica max-plus para o caminho mais longo em um grafo dirigido acíclico.

## Algoritmo e exemplo resolvido

O algoritmo tem três etapas. Primeiro, ordenar topologicamente o grafo dirigido acíclico das atividades. Segundo, realizar a passagem direta para calcular $ES$ e $EF$ e a duração do projeto $T$. Terceiro, realizar a passagem inversa para calcular $LF$ e $LS$, depois avaliar a folga $LF - EF$ e marcar as atividades de folga nula como críticas.

Exemplo resolvido. Um projeto tem dois caminhos paralelos do início ao fim. O primeiro caminho contém atividades de durações 3 e 5, enquanto o segundo caminho é uma única atividade de duração 6. Os comprimentos dos caminhos são
$$3 + 5 = 8, \qquad 6.$$
A duração do projeto é, portanto, $\max(8,6) = 8$ e a atividade única tem folga $8 - 6 = 2$.

Para uma única atividade com início mais cedo 2, duração 4 e término mais tarde 11, seu término mais cedo é $2 + 4 = 6$, então sua folga total é
$$\text{folga} = LF - EF = 11 - 6 = 5.$$
Equivalentemente, $LF - d - ES = 11 - 4 - 2 = 5$.

## Contraexemplo

Se o grafo de precedências contém um ciclo dirigido, a recorrência direta nunca alcança uma ordenação bem definida. Por exemplo, a atividade A deve seguir B e B deve seguir A, então cada uma tem início mais cedo pelo menos igual ao término da outra mais uma duração positiva; as desigualdades são inconsistentes e não existe cronograma viável.

Um segundo contraexemplo é tratar o caminho com o maior número de atividades como crítico. Um caminho com cinco atividades de duração 1 cada tem comprimento 5, enquanto uma única atividade de duração 9 tem comprimento 9 e determina a duração do projeto. Contar atividades em vez de somar durações identifica incorretamente o caminho crítico.

## Erros comuns

Os estudantes frequentemente calculam a folga como $LS - LF$ em vez de $LS - ES$ ou $LF - EF$, misturando tempos de início e de término. Outro erro comum usa o início mais cedo de uma sucessora como o término mais tarde de sua predecessora sem tomar o mínimo sobre todas as sucessoras. Os valores da passagem inversa devem se propagar para trás por todas as sucessoras, de modo que uma predecessora aguarda o menor início mais tarde entre as sucessoras.

Um erro adicional é supor que o caminho crítico é único. Empates nas durações dos caminhos produzem múltiplos caminhos críticos e comprimir uma atividade crítica pode revelar outro caminho como crítico.

## Conceitos relacionados

O CPM é um programa dinâmico de caminho mais longo em um grafo dirigido acíclico e baseia-se na ordenação topológica e nos cálculos de caminhos em grafos dirigidos acíclicos. Ele é estendido pelo PERT com durações estocásticas e pela compressão de tempo-custo quando as durações se tornam decisões negociáveis, e fundamenta o agendamento de projetos com restrições de recursos.
