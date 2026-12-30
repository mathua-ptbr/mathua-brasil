# Ciclos Hamiltonianos

## Visitando Cada Vértice Uma Vez

Um ciclo hamiltoniano é um passeio fechado que visita cada vértice de um grafo exatamente uma vez e retorna ao seu ponto de partida. A definição diz respeito aos vértices, e não às arestas, o que o distingue de um circuito euleriano. Um grafo que possui tal ciclo é chamado de hamiltoniano.

Decidir se um grafo é hamiltoniano é difícil em geral, por isso os cursos se apoiam em condições suficientes e em pequenas famílias cuja estrutura é conhecida. Os grafos completos são o exemplo mais simples, porque todas as arestas possíveis estão presentes. Os próprios ciclos são hamiltonianos por definição.

## A Condição Suficiente de Dirac

O teorema de Dirac afirma que um grafo simples com n pelo menos três vértices é hamiltoniano quando todo vértice tem grau pelo menos n/2. A hipótese é suficiente, mas não necessária, de modo que um grafo pode ser hamiltoniano com graus menores. O teorema é mais útil quando o grafo é denso.

Para aplicar a condição, calcule o grau mínimo e compare-o com a metade do número de vértices. Se a cota for satisfeita, o grafo é hamiltoniano sem qualquer busca adicional. Se a cota falhar, o teorema nada diz e outro argumento é necessário.

## Contando Ciclos

O grafo completo K_n tem (n-1)!/2 ciclos hamiltonianos distintos. Fixar um vértice inicial elimina as escolhas rotacionais, e inverter a ordem elimina as duas direções. A fórmula cresce rapidamente, e é por isso que listar ciclos manualmente só é prático para n muito pequeno.

Para um grafo ciclo C_n há exatamente um ciclo hamiltoniano, a saber, o próprio ciclo. Portanto, contar ciclos hamiltonianos depende fortemente da família de grafos, e não apenas do número de vértices.
