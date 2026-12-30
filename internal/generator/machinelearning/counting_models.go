package machinelearning

import "github.com/chuma-beep/mathua/internal/generator"

func nlpTransformerProblem() generator.Problem {
	return countMLVerdicts("Quantas destas afirmações sobre transformers em PLN são verdadeiras?", []mlVerdict{
		{"A autoatenção permite que cada token use contexto de toda a sequência", true, "cada posição atende às outras"},
		{"A codificação posicional fornece a ordem das palavras", true, "a atenção sozinha não tem ordem"},
		{"A atenção multi-cabeça usa vários subespaços de representação", true, "cada cabeça aprende uma projeção diferente"},
		{"A atenção é quadrática no comprimento da sequência", true, "a matriz de pontuações é n por n"},
		{"Um decodificador usa uma máscara causal", true, "os tokens futuros ficam ocultos"},
		{"O pré-treinamento é seguido de ajuste fino", true, "um modelo pré-treinado é adaptado"},
		{"Os pesos de atenção somam um", true, "o softmax normaliza cada linha"},
		{"Ele lida com dependências de longo alcance melhor que uma RNN simples", true, "o comprimento do caminho é curto"},
		{"É apenas um saco de palavras", false, "a ordem entra pela atenção e pelas codificações"},
		{"Ele processa tokens com uma recorrência", false, "não há estado recorrente"},
		{"Ele não precisa de informação posicional", false, "a ordem deve ser injetada"},
		{"Ele tem apenas uma cabeça de atenção", false, "a atenção multi-cabeça é o padrão"},
		{"A atenção exata é linear no comprimento da sequência", false, "ela é quadrática"},
		{"Um decodificador é bidirecional", false, "ele é mascarado e causal"},
		{"Ele não consegue modelar dependências de longo alcance", false, "isso é um ponto forte"},
		{"É um conjunto fixo de regras gramaticais", false, "é uma rede aprendida"},
	})
}

func qlearningProblem() generator.Problem {
	return countMLVerdicts("Quantas destas afirmações sobre Q-learning são verdadeiras?", []mlVerdict{
		{"É off-policy", true, "ele aprende valores gulosos a partir de comportamento exploratório"},
		{"É livre de modelo", true, "ele não precisa de modelo de transição"},
		{"Atualiza Q em direção à recompensa mais o máximo descontado do próximo Q", true, "o alvo de Bellman"},
		{"O épsilon-ganancioso explora com probabilidade épsilon", true, "caso contrário, ele explora"},
		{"Q(s,a) estima o retorno descontado esperado", true, "não a recompensa imediata"},
		{"Ele converge com exploração suficiente", true, "cada par deve ser visitado com frequência suficiente"},
		{"O alvo usa o máximo sobre as próximas ações", true, "o valor ganancioso"},
		{"Um desconto de zero reduz o alvo à recompensa", true, "o termo futuro se anula"},
		{"É on-policy", false, "isso é SARSA"},
		{"Requer um modelo do ambiente", false, "é livre de modelo"},
		{"Atualiza apenas um valor de estado", false, "atualiza valores de ação"},
		{"Não precisa de exploração", false, "ações não visitadas não podem ser avaliadas"},
		{"Q é apenas a recompensa imediata", false, "é um retorno"},
		{"Converge sem visitar um estado", false, "o valor permanece desconhecido"},
		{"É um método de gradiente de política", false, "é baseado em valor"},
		{"O alvo é apenas a recompensa", false, "o termo futuro com bootstrap é incluído"},
	})
}

func policyGradientProblem() generator.Problem {
	return countMLVerdicts("Quantas dessas afirmações sobre gradientes de política são verdadeiras?", []mlVerdict{
		{"REINFORCE é um método de gradiente de política de Monte Carlo", true, "usa retornos de episódios completos"},
		{"É on-policy", true, "as trajetórias vêm da política atual"},
		{"Usa retornos amostrados para ponderar a função de escore", true, "o estimador REINFORCE"},
		{"É não viesado, mas tem alta variância", true, "uma linha de base reduz a variância"},
		{"Uma linha de base não adiciona viés", true, "ela apenas centraliza o estimador"},
		{"A vantagem é Q menos V", true, "ela mede a ação em relação à sua média de estado"},
		{"A regularização por entropia incentiva a exploração", true, "ela recompensa políticas incertas"},
		{"Ela otimiza a política diretamente", true, "não há alvo de valor separado"},
		{"É off-policy", false, "ela precisa de trajetórias atuais"},
		{"Ela é não enviesada com baixa variância por si só", false, "a variância é o principal problema"},
		{"Requer um modelo do ambiente", false, "é livre de modelo"},
		{"Ela só pode produzir políticas determinísticas", false, "ela geralmente produz políticas estocásticas"},
		{"Uma linha de base introduz viés", false, "uma linha de base apenas de estado deixa o gradiente não enviesado"},
		{"Ela não precisa de amostragem", false, "a expectativa é estimada a partir de amostras"},
		{"A vantagem é V menos Q", false, "o sinal é invertido"},
		{"Ela é o mesmo que Q-learning", false, "uma é baseada em política, a outra baseada em valor"},
	})
}

func bertProblem() generator.Problem {
	return countMLVerdicts("Quantas dessas afirmações sobre o BERT são verdadeiras?", []mlVerdict{
		{"O BERT é um codificador bidirecional", true, "o contexto à esquerda e à direita é usado"},
		{"A modelagem de linguagem mascarada é uma tarefa de pré-treinamento", true, "os tokens mascarados são previstos"},
		{"A previsão de próxima frase é uma tarefa de pré-treinamento", true, "um segundo objetivo binário"},
		{"Um BERT pré-treinado é ajustado por tarefa downstream", true, "a mesma base é adaptada"},
		{"O BERT base tem 12 camadas e largura 768", true, "a configuração base"},
		{"O BERT base usa 12 cabeças de atenção", true, "a largura da cabeça é 64"},
		{"Cerca de 15 por cento dos tokens são mascarados", true, "a taxa de mascaramento padrão"},
		{"Suas embeddings são contextuais", true, "a representação depende dos vizinhos"},
		{"É um modelo apenas decodificador", false, "é um codificador"},
		{"Usa uma máscara causal", false, "é bidirecional"},
		{"Ele apenas prevê o próximo token", false, "ele preenche tokens mascarados"},
		{"Não precisa de pré-treinamento", false, "o pré-treinamento é o ponto central"},
		{"O BERT base tem 24 camadas", false, "isso é o BERT large"},
		{"Ele mascara todos os tokens", false, "apenas cerca de 15 por cento"},
		{"É unidirecional", false, "é bidirecional"},
		{"É treinado do zero para cada tarefa", false, "ele é ajustado fino"},
	})
}

func actorCriticProblem() generator.Problem {
	return countMLVerdicts("Quantas destas afirmações sobre métodos ator-crítico são verdadeiras?", []mlVerdict{
		{"O ator contém a política", true, "ele seleciona ações"},
		{"O crítico estima uma função de valor", true, "ele fornece a linha de base"},
		{"A vantagem é Q menos V", true, "a ação é comparada com seu valor de estado"},
		{"O erro TD é recompensa mais valor descontado seguinte menos valor atual", true, "o erro de um passo"},
		{"A2C executa atores síncronos", true, "A3C é a variante assíncrona"},
		{"GAE generaliza a estimativa de vantagem", true, "ele troca viés por variância"},
		{"DDPG é um método ator-crítico para ações contínuas", true, "um ator determinístico com um crítico"},
		{"O crítico fornece uma linha de base", true, "ele centraliza a atualização da política"},
		{"O ator estima o valor", false, "o crítico faz"},
		{"O crítico mantém a política", false, "o ator faz"},
		{"Nenhuma linha de base é usada", false, "o crítico é a linha de base"},
		{"A2C é assíncrono", false, "A2C é síncrono"},
		{"A vantagem é V menos Q", false, "o sinal é invertido"},
		{"Ele só lida com ações discretas", false, "existem variantes contínuas"},
		{"Ele nunca faz bootstrap", false, "o crítico faz bootstrap a partir do próximo estado"},
		{"O ator é atualizado apenas com retornos brutos", false, "ele usa a vantagem"},
	})
}

func logisticRegressionProblem() generator.Problem {
	return countMLVerdicts("Quantas dessas afirmações sobre regressão logística são verdadeiras?", []mlVerdict{
		{"Ela mapeia um escore linear através da sigmoide", true, "a saída é uma probabilidade"},
		{"A entropia cruzada é sua perda natural", true, "ela é a verossimilhança de Bernoulli"},
		{"Sua fronteira de decisão é linear", true, "o escore é zero em um hiperplano"},
		{"Ela produz uma probabilidade", true, "a sigmoide mapeia para 0 e 1"},
		{"O log-odds é linear nas entradas", true, "log(p/(1-p)) = w*x + b"},
		{"Sua perda é convexa", true, "sem mínimos locais"},
		{"Um limiar de 0,5 classifica pelo sinal do escore", true, "a fronteira"},
		{"Os coeficientes codificam os efeitos das características no log-odds", true, "uma interpretação padrão"},
		{"Ela produz um escore real ilimitado", false, "a sigmoide limita a saída"},
		{"O erro quadrático médio é sua perda natural", false, "a entropia cruzada é"},
		{"Sua fronteira é sempre não linear", false, "ela é linear"},
		{"Ele prevê uma classe diretamente, sem probabilidade", false, "ele prevê uma probabilidade"},
		{"Ele não tem termo de intercepto", false, "um viés é padrão"},
		{"Ele é um modelo não paramétrico", false, "ele tem coeficientes fixos"},
		{"Ele não pode ser regularizado", false, "Existem variantes L1 e L2"},
		{"Ele exige classes balanceadas", false, "pesos de classe podem ajustar o ajuste"},
	})
}

func vanishingGradientProblem() generator.Problem {
	return countMLVerdicts("Quantas destas afirmações sobre gradientes que desaparecem e explodem são verdadeiras?", []mlVerdict{
		{"A derivada da sigmoide é no máximo 0,25", true, "seu pico é um quarto"},
		{"A multiplicação repetida de derivadas pequenas encolhe o gradiente", true, "a profundidade o transforma em um produto"},
		{"A ReLU ajuda a mitigar gradientes que desaparecem", true, "sua derivada é 1 no lado positivo"},
		{"Conexões residuais dão aos gradientes um caminho curto", true, "o caminho de identidade os carrega"},
		{"O recorte de gradiente visa gradientes que explodem", true, "ele limita a norma da atualização"},
		{"O gradiente em uma camada inicial é um produto das derivadas das camadas", true, "a regra da cadeia"},
		{"A normalização em lote pode ajudar a estabilizar gradientes", true, "ela controla a escala de ativação"},
		{"Os portões da LSTM mitigam gradientes que desaparecem", true, "o estado da célula carrega informação"},
		{"A derivada da sigmoide é maior que 1", false, "ela atinge o pico em 0,25"},
		{"Gradientes em redes profundas sempre explodem", false, "eles podem desaparecer ou explodir"},
		{"A ReLU causa gradientes que desaparecem", false, "ela os reduz"},
		{"O recorte corrige gradientes que desaparecem", false, "isso limita grandes gradientes"},
		{"A profundidade não tem efeito sobre o gradiente", false, "a profundidade multiplica os fatores"},
		{"Gradientes que desaparecem são apenas um problema de dados", false, "eles vêm da arquitetura"},
		{"Conexões residuais pioram os gradientes que desaparecem", false, "elas ajudam"},
		{"Uma taxa de aprendizado zero é o remédio", false, "nenhum aprendizado ocorreria"},
	})
}

func imbalanceProblem() generator.Problem {
	return countMLVerdicts("Quantas dessas afirmações sobre desbalanceamento de classes são verdadeiras?", []mlVerdict{
		{"A acurácia pode ser enganosa sob desbalanceamento", true, "a classe majoritária domina"},
		{"Precisão e revocação separam os dois tipos de erro", true, "elas descrevem a classe positiva"},
		{"A reamostragem pode tratar o desbalanceamento", true, "ela altera as frequências das classes"},
		{"Pesos de classe podem tratar o desbalanceamento", true, "eles alteram o custo"},
		{"Um conjunto de dados com 990 negativos e 10 positivos dá 99 por cento de acurácia a um modelo que sempre prevê negativo", true, "990/1000"},
		{"Curvas de precisão-revocação costumam ser mais informativas que a ROC sob desbalanceamento", true, "PR foca nos positivos"},
		{"A subamostragem descarta dados da maioria", true, "informação é perdida"},
		{"Divisões estratificadas preservam as proporções das classes", true, "cada partição mantém a mistura"},
		{"A acurácia sozinha é suficiente", false, "ela esconde erros da minoria"},
		{"O remédio é remover a classe minoritária", false, "isso descarta o sinal"},
		{"Um modelo que sempre prevê negativo obtém 50 por cento de acurácia", false, "ele obtém a parcela da maioria"},
		{"A acurácia balanceada sempre é igual à acurácia simples", false, "elas diferem sob desbalanceamento"},
		{"Pesos de classe alteram o número de exemplos", false, "eles alteram os pesos da perda"},
		{"O subamostragem adiciona dados da classe majoritária", false, "ela remove dados"},
		{"A precisão sempre é igual ao recall", false, "elas medem erros diferentes"},
		{"A classe majoritária é sempre a classe positiva", false, "depende da rotulagem"},
	})
}

func ensembleProblem() generator.Problem {
	return countMLVerdicts("Quantas dessas afirmações sobre ensembles são verdadeiras?", []mlVerdict{
		{"O bagging treina modelos em amostras bootstrap", true, "reamostragem com reposição"},
		{"As florestas aleatórias escolhem um subconjunto aleatório de atributos em cada divisão", true, "as árvores são descorrelacionadas"},
		{"O bagging reduz principalmente a variância", true, "a média estabiliza as previsões"},
		{"O boosting reduz principalmente o viés", true, "cada aprendiz corrige os resíduos"},
		{"A média de erros parcialmente independentes os cancela", true, "a variância da média diminui"},
		{"O boosting treina aprendizes sequencialmente", true, "cada um depende do ajuste anterior"},
		{"O stacking usa um meta-aprendiz", true, "ele combina as previsões base"},
		{"Mais árvores geralmente reduzem a variância até certo ponto", true, "a média se estabiliza"},
		{"O bagging reduz principalmente o viés", false, "ele reduz a variância"},
		{"O boosting só reduz a variância", false, "ele reduz o viés principalmente"},
		{"Uma floresta aleatória é uma única árvore", false, "ela é um ensemble"},
		{"O bagging treina no conjunto de teste", false, "ele treina em dados de treinamento reamostrados"},
		{"O boosting treina aprendizes independentemente em paralelo", false, "os estágios são sequenciais"},
		{"A média aumenta a variância", false, "ele reduz a variância"},
		{"Um ensemble sempre sofre overfitting", false, "a média geralmente ajuda"},
		{"Uma floresta aleatória não tem aleatoriedade", false, "ela usa bootstrap e amostragem de atributos"},
	})
}
