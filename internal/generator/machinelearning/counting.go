package machinelearning

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

// A count question asks how many of eight statements are true. Each pool holds
// sixteen statements with eight true and eight false cases, so the answer can
// be drawn uniformly from 0 to 8 and every statement is explained afterwards.
type mlVerdict struct {
	label string
	yes   bool
	note  string
}

const mlDraw = 8

func countMLVerdicts(lead string, pool []mlVerdict) generator.Problem {
	var yes, no []mlVerdict
	for _, v := range pool {
		if v.yes {
			yes = append(yes, v)
		} else {
			no = append(no, v)
		}
	}
	count := rand.Intn(mlDraw + 1)
	if count > len(yes) {
		count = len(yes)
	}
	if mlDraw-count > len(no) {
		count = mlDraw - len(no)
	}
	rand.Shuffle(len(yes), func(i, j int) { yes[i], yes[j] = yes[j], yes[i] })
	rand.Shuffle(len(no), func(i, j int) { no[i], no[j] = no[j], no[i] })
	chosen := append([]mlVerdict{}, yes[:count]...)
	chosen = append(chosen, no[:mlDraw-count]...)
	rand.Shuffle(len(chosen), func(i, j int) { chosen[i], chosen[j] = chosen[j], chosen[i] })

	answer := strconv.Itoa(count)
	question := lead
	for attempt := 0; attempt < 40; attempt++ {
		var parts []string
		for i, v := range chosen {
			parts = append(parts, fmt.Sprintf("(%c) %s", 'a'+i, v.label))
		}
		question = fmt.Sprintf("%s %s (digite um número)", lead, strings.Join(parts, "\n"))
		if !strings.Contains(question, answer) {
			break
		}
		rand.Shuffle(len(chosen), func(i, j int) { chosen[i], chosen[j] = chosen[j], chosen[i] })
	}

	var notes []string
	for _, v := range chosen {
		word := "falso"
		if v.yes {
			word = "verdadeiro"
		}
		notes = append(notes, fmt.Sprintf("%s: %s, %s", v.label, word, v.note))
	}
	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: fmt.Sprintf("Exatamente %d das 8 afirmações são verdadeiras. %s", count, strings.Join(notes, " ")),
		Facts:       map[string]string{"count": answer},
	}
}

func crossEntropyProblem() generator.Problem {
	return countMLVerdicts("Quantas destas afirmações sobre entropia cruzada são verdadeiras?", []mlVerdict{
		{"Para um rótulo one-hot a perda é menos o log da probabilidade prevista da classe verdadeira", true, "o termo sobrevivente é -log p"},
		{"A entropia cruzada é não negativa", true, "as probabilidades estão entre 0 e 1"},
		{"Para um rótulo de Bernoulli ela é igual à log-verossimilhança negativa", true, "as duas expressões são iguais"},
		{"Com softmax seu gradiente nos logits é previsto menos alvo", true, "o jacobiano do softmax cancela o log"},
		{"Ela penaliza muito fortemente uma previsão errada com alta confiança", true, "a perda cresce sem limite quando p tende a 0"},
		{"A entropia cruzada binária usa y log p mais (1-y) log(1-p)", true, "o rótulo seleciona um termo"},
		{"Para logits de softmax a perda é convexa", true, "a forma log-sum-exp é convexa"},
		{"A entropia cruzada é igual à divergência KL mais a entropia da distribuição dos rótulos", true, "uma decomposição padrão"},
		{"A entropia cruzada é limitada superiormente por 1", false, "ela é ilimitada quando a probabilidade da classe verdadeira tende a 0"},
		{"Ela ignora qual classe é a verdadeira", false, "apenas a probabilidade da classe verdadeira entra"},
		{"O erro quadrático médio é sempre a melhor perda de classificação", false, "a entropia cruzada corresponde à saída probabilística"},
		{"Seu gradiente nos logits é o previsto mais o alvo", false, "o gradiente é o previsto menos o alvo"},
		{"Ela se aplica apenas à regressão", false, "ela é a perda padrão de classificação"},
		{"A entropia cruzada com softmax não é diferenciável", false, "ela é diferenciável em todos os pontos"},
		{"A perda cai quando a probabilidade da classe verdadeira cai", false, "ela sobe nesse caso"},
		{"A entropia cruzada é a mesma quantidade que a acurácia", false, "a acurácia conta rótulos corretos, a perda pontua probabilidades"},
	})
}

func overfittingProblem() generator.Problem {
	return countMLVerdicts("Quantas dessas afirmações sobre overfitting são verdadeiras?", []mlVerdict{
		{"Ela se manifesta como baixa perda de treino e alta perda de validação", true, "a diferença é a assinatura"},
		{"Mais dados de treino geralmente a reduzem", true, "mais evidências restringem o ajuste"},
		{"A regularização geralmente a reduz", true, "uma penalidade restringe a hipótese"},
		{"Um modelo mais simples geralmente a reduz", true, "menor capacidade ajusta menos o ruído"},
		{"A parada antecipada pode reduzi-la", true, "o treino para antes que o ruído seja ajustado"},
		{"Significa que o modelo memorizou ruído no conjunto de treino", true, "o ruído não pode generalizar"},
		{"Uma grande lacuna entre treino e validação aponta para variância", true, "o modelo é instável entre amostras"},
		{"A validação cruzada pode detectá-la", true, "as dobras separadas expõem a lacuna"},
		{"É sempre um sinal de um modelo saudável", false, "é uma falha em generalizar"},
		{"A perda de validação é normalmente menor que a perda de treino", false, "a lacuna inversa é a preocupação"},
		{"Adicionar parâmetros sempre melhora a generalização", false, "a capacidade pode ajustar ruído"},
		{"Overfitting é o mesmo que alto viés", false, "é alta variância"},
		{"Ajustar no conjunto de teste é um remédio aceitável", false, "isso vaza o conjunto de teste"},
		{"Dropout piora a generalização", false, "dropout é um regularizador"},
		{"Alta acurácia de treino sozinha prova generalização", false, "o desempenho em dados separados é o teste"},
		{"Não pode ocorrer com um modelo pequeno", false, "até modelos pequenos podem sofrer overfitting em dados pequenos"},
	})
}

func dropoutProblem() generator.Problem {
	return countMLVerdicts("Quantas dessas afirmações sobre dropout são verdadeiras?", []mlVerdict{
		{"Ele zera ativações aleatoriamente durante o treino", true, "a máscara é amostrada a cada passagem"},
		{"O dropout invertido escala os sobreviventes por 1/(1-p)", true, "a ativação esperada é preservada"},
		{"Ele é desativado na inferência", true, "a predição usa a rede completa"},
		{"Ele atua como um regularizador", true, "ele desencoraja a dependência de unidades individuais"},
		{"Ele reduz a coadaptação dos neurônios", true, "as unidades não podem depender de parceiros fixos"},
		{"Ele aproxima um ensemble de sub-redes", true, "cada máscara é uma sub-rede com pesos compartilhados"},
		{"Aqui p é a probabilidade de descartar uma unidade", true, "p é a taxa de descarte"},
		{"É aplicado por ativação em vez de por camada", true, "cada unidade recebe uma máscara independente"},
		{"É aplicado no momento do teste", false, "a máscara fica desativada na inferência"},
		{"Aumenta a coadaptação", false, "faz o oposto"},
		{"É determinístico", false, "as máscaras são aleatórias"},
		{"Aqui p é a probabilidade de manter uma unidade", false, "a probabilidade de manter é 1-p"},
		{"Substitui a normalização em lote", false, "os dois mecanismos são diferentes"},
		{"É usado apenas na camada de saída", false, "normalmente é usado em camadas ocultas"},
		{"Sempre reduz a perda de treinamento", false, "a perda de treinamento geralmente aumenta enquanto a validação melhora"},
		{"Não tem efeito sobre a variância", false, "é um regularizador que reduz a variância"},
	})
}

func rnnProblem() generator.Problem {
	return countMLVerdicts("Quantas dessas afirmações sobre redes recorrentes são verdadeiras?", []mlVerdict{
		{"Uma RNN carrega um estado oculto ao longo dos passos de tempo", true, "o estado é a memória"},
		{"Compartilha pesos ao longo dos passos de tempo", true, "a mesma matriz recorrente é reutilizada"},
		{"RNNs simples podem sofrer com gradientes que desaparecem", true, "a multiplicação repetida os encolhe"},
		{"LSTMs usam portas de entrada, esquecimento e saída", true, "as portas controlam o estado da célula"},
		{"Desdobrar uma RNN dá uma computação feedforward profunda", true, "cada passo de tempo se torna uma camada"},
		{"Pode processar sequências de comprimento variável", true, "a recorrência é aplicada passo a passo"},
		{"O treinamento usa retropropagação através do tempo", true, "o grafo desdobrado é diferenciado"},
		{"A ordem da sequência de entrada importa", true, "o estado depende da ordem"},
		{"Não compartilha pesos ao longo do tempo", false, "os pesos são compartilhados"},
		{"É uma rede puramente feedforward", false, "a recorrência é a característica definidora"},
		{"Seus gradientes são sempre estáveis", false, "eles podem desaparecer ou explodir"},
		{"As LSTMs não têm portas", false, "elas têm três portas padrão"},
		{"Não consegue processar sequências", false, "sequências são o seu propósito"},
		{"Seu estado oculto é independente do passado", false, "o estado resume o passado"},
		{"Não tem parâmetros aprendíveis", false, "tem pesos recorrentes e de entrada"},
		{"A ordem de treinamento é irrelevante para a perda", false, "a ordem da sequência altera a computação"},
	})
}

func batchNormProblem() generator.Problem {
	return countMLVerdicts("Quantas destas afirmações sobre normalização em lote são verdadeiras?", []mlVerdict{
		{"Normaliza as ativações para média 0 e variância 1", true, "as estatísticas do lote padronizam cada característica"},
		{"Tem escala gama e deslocamento beta aprendíveis", true, "a etapa afim restaura a capacidade"},
		{"O treinamento usa estatísticas do lote atual", true, "o lote fornece os momentos"},
		{"A inferência usa médias móveis", true, "estatísticas populacionais substituem as estatísticas do lote"},
		{"Pode permitir uma taxa de aprendizado maior", true, "estabiliza a otimização"},
		{"Costuma ser aplicada antes da ativação", true, "uma ordenação comum"},
		{"Reduz a sensibilidade à inicialização", true, "a normalização controla a escala"},
		{"Seu comportamento depende do tamanho do lote", true, "lotes pequenos geram momentos ruidosos"},
		{"O treinamento usa estatísticas do conjunto de teste", false, "isso vazaria os dados de teste"},
		{"Não tem parâmetros aprendíveis", false, "gama e beta são aprendidos"},
		{"É aplicada apenas após o softmax", false, "é usada em todas as camadas ocultas"},
		{"É sempre aplicada após a ativação", false, "a ordem usual é antes"},
		{"É independente do lote", false, "os momentos do lote entram no treinamento"},
		{"Ela substitui o dropout", false, "os dois são regularizadores separados"},
		{"Não pode ser usada em redes convolucionais", false, "é padrão em CNNs"},
		{"Elimina a necessidade de qualquer função de ativação", false, "normalização não é uma ativação"},
	})
}

func rocProblem() generator.Problem {
	return countMLVerdicts("Quantas destas afirmações sobre curvas ROC são verdadeiras?", []mlVerdict{
		{"Os eixos são taxa de verdadeiros positivos e taxa de falsos positivos", true, "TPR contra FPR"},
		{"Uma AUC de 0,5 corresponde a uma ordenação aleatória", true, "a diagonal é o acaso"},
		{"Uma AUC de 1 significa separação perfeita", true, "todo positivo supera todo negativo"},
		{"A curva percorre o limiar de classificação", true, "cada limiar fornece um ponto"},
		{"A AUC é invariante ao balanceamento de classes", true, "ela ordena dentro das classes"},
		{"A AUC é igual à probabilidade de um positivo pontuar acima de um negativo", true, "a interpretação de ordenação"},
		{"A diagonal é a linha de base do acaso", true, "nenhuma discriminação"},
		{"Precisão-revocação costuma ser mais informativa sob desbalanceamento", true, "PR foca na classe positiva"},
		{"ROC plota precisão contra revocação", false, "essa é a curva PR"},
		{"Uma AUC de 0 é o pior classificador possível", false, "0 é ordenação perfeitamente invertida"},
		{"A AUC depende do limiar escolhido", false, "integra sobre todos os limiares"},
		{"AUC maior sempre significa melhor calibração", false, "AUC mede ordenação, não calibração"},
		{"ROC exige classes balanceadas", false, "é definida para qualquer balanceamento de classes"},
		{"AUC é o mesmo que acurácia", false, "a acurácia usa um único limiar"},
		{"ROC plota a perda em função do tempo de treinamento", false, "plota taxas"},
		{"O limiar é fixado em 0,5 ao traçar a curva", false, "o limiar varia"},
	})
}

func transformerProblem() generator.Problem {
	return countMLVerdicts("Quantas destas afirmações sobre transformers são verdadeiras?", []mlVerdict{
		{"A autoatenção compara cada token com todos os outros tokens", true, "todos os pares consulta-chave são pontuados"},
		{"Com n tokens, a matriz de pontuações de atenção é n por n", true, "uma linha por consulta"},
		{"A atenção multi-cabeça divide a largura do modelo entre as cabeças", true, "cada cabeça tem largura d_model/h"},
		{"A codificação posicional fornece informação de ordem", true, "a atenção sozinha é equivariante a permutações"},
		{"A atenção custa O(n^2) no comprimento da sequência", true, "a matriz de pontuações é quadrática"},
		{"A normalização de camada é usada no bloco", true, "ela estabiliza o treinamento"},
		{"Conexões residuais são usadas no bloco", true, "elas carregam informação entre camadas"},
		{"Um decodificador usa uma máscara causal", true, "ela impede olhar para frente"},
		{"É construído sobre um estado recorrente", false, "não há recorrência"},
		{"A atenção é linear no comprimento da sequência", false, "a matriz de pontuações é quadrática"},
		{"Nenhuma informação posicional é necessária", false, "a ordem deve ser injetada"},
		{"Usa apenas uma cabeça de atenção", false, "a atenção multi-cabeça é o padrão"},
		{"Os pesos de atenção ficam sem normalização", false, "o softmax os normaliza"},
		{"Um decodificador pode atender a tokens futuros", false, "a máscara causal os bloqueia"},
		{"Não tem conexões residuais", false, "residuais são padrão"},
		{"Aceita apenas um comprimento de sequência fixo", false, "comprimentos variáveis são preenchidos ou empacotados"},
	})
}

func ganProblem() generator.Problem {
	return countMLVerdicts("Quantas destas afirmações sobre GANs são verdadeiras?", []mlVerdict{
		{"Uma GAN treina um gerador e um discriminador", true, "duas redes concorrentes"},
		{"O treinamento é um jogo minimax", true, "cada jogador otimiza contra o outro"},
		{"No equilíbrio de Nash o discriminador produz 0,5", true, "real e falso são indistinguíveis"},
		{"Colapso de modo significa que o gerador cobre poucos modos", true, "a diversidade é perdida"},
		{"A GAN de Wasserstein usa uma distância de transporte de terra", true, "o crítico a estima"},
		{"O discriminador fornece um gradiente ao gerador", true, "o gerador aprende através de D"},
		{"O treinamento é adversarial", true, "as duas perdas se opõem"},
		{"O discriminador classifica real contra falso", true, "essa é a sua tarefa"},
		{"Treina uma única rede", false, "há duas redes"},
		{"O gerador produz rótulos de classe", false, "ele produz amostras"},
		{"O treinamento é sempre estável", false, "a instabilidade é comum"},
		{"O colapso de modo é um sinal de treinamento saudável", false, "é um modo de falha"},
		{"O discriminador nunca é treinado", false, "ele é treinado junto com G"},
		{"Uma GAN fornece uma verossimilhança explícita", false, "ela é implícita"},
		{"O gerador não tem entrada latente", false, "ele mapeia ruído para amostras"},
		{"O discriminador produz uma entre dez classes", false, "ele produz uma pontuação real-falso"},
	})
}

func adamProblem() generator.Problem {
	return countMLVerdicts("Quantas dessas afirmações sobre o Adam são verdadeiras?", []mlVerdict{
		{"Ele mantém estimativas do primeiro e do segundo momento", true, "média e gradiente ao quadrado"},
		{"Ele aplica correção de viés a ambos os momentos", true, "os zeros iniciais são corrigidos"},
		{"Os padrões são beta1 0,9 e beta2 0,999", true, "configurações padrão"},
		{"Ele adapta o tamanho do passo por parâmetro", true, "cada peso tem sua própria taxa"},
		{"Ele combina momento com o escalonamento do RMSProp", true, "um método híbrido"},
		{"A atualização é eta vezes m-chapéu sobre a raiz quadrada de v-chapéu mais épsilon", true, "a regra do Adam"},
		{"É um otimizador adaptativo", true, "a taxa efetiva varia"},
		{"Com beta 0,9 o horizonte de memória é de cerca de 10 passos", true, "1/(1-beta)"},
		{"Ele usa um único tamanho de passo global", false, "a taxa é por parâmetro"},
		{"Ele ignora a correção de viés", false, "a correção de viés é central"},
		{"Ele rastreia apenas o primeiro momento", false, "ele rastreia ambos os momentos"},
		{"O beta1 padrão é 0,999", false, "esse é o beta2"},
		{"Ele exige uma perda convexa", false, "ele é usado para redes não convexas"},
		{"É exatamente o gradiente descendente estocástico", false, "ele é adaptativo"},
		{"O segundo momento é o gradiente bruto", false, "é a média dos gradientes ao quadrado"},
		{"Não tem termo épsilon", false, "o épsilon estabiliza a divisão"},
	})
}

func augmentationProblem() generator.Problem {
	return countMLVerdicts("Quantas dessas afirmações sobre aumento de dados são verdadeiras?", []mlVerdict{
		{"Aumenta a variedade dos dados de treinamento", true, "as transformações criam novas visões"},
		{"Geralmente reduz o sobreajuste", true, "mais variedade restringe o ajuste"},
		{"É aplicado durante o treinamento", true, "os dados de teste permanecem limpos"},
		{"Mixup e cutout são métodos de aumento de dados", true, "ambos criam amostras alteradas"},
		{"Pode aproximar a invariância a uma transformação", true, "o modelo vê cópias transformadas"},
		{"Ele atua como um regularizador", true, "restringe aquilo em que o modelo pode se basear"},
		{"Usa transformações que preservam o rótulo", true, "o rótulo deve permanecer correto"},
		{"Pode melhorar a robustez", true, "entradas mais variadas são cobertas"},
		{"É aplicado no momento do teste", false, "isso mudaria a avaliação"},
		{"Substitui o modelo", false, "altera os dados"},
		{"Garante maior acurácia", false, "nenhum método garante isso"},
		{"Aumenta o sobreajuste", false, "normalmente o reduz"},
		{"Usa apenas espelhamentos horizontais", false, "existem muitas transformações"},
		{"Pode alterar os rótulos arbitrariamente", false, "as transformações devem preservar o rótulo"},
		{"Não tem efeito de regularização", false, "é um regularizador"},
		{"Torna o conjunto de dados menor", false, "expande os dados efetivos"},
	})
}
