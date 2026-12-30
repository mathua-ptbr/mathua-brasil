package optimization

import (
	"fmt"

	"github.com/chuma-beep/mathua/internal/generator"
)

// Wave 13 extends the optimization domain to one hundred and fifty concepts.
// The families reuse the Wave 12 adapter: three integer-valued closures per
// concept, selected by the ordinal, so the numeric grader can check every
// answer.
var wave13Families = map[string][3]func() trio{
	// -----------------------------------------------------------------------
	// Variance-reduced methods
	// -----------------------------------------------------------------------
	"optim.svrg": {
		func() trio {
			g, h, mean := limit(2, 20), limit(2, 20), limit(2, 20)
			return mk(fmt.Sprintf("Uma correção SVRG usa o gradiente do snapshot %d para um ponto cujo gradiente verdadeiro é %d, e a média do snapshot é %d. Informe g - h + m.", g, h, mean), g-h+mean,
				fmt.Sprintf("%d - %d + %d = %d, o que mantém o estimador não viesado enquanto reduz sua variância.", g, h, mean, g-h+mean))
		},
		func() trio {
			inner, full := limit(5, 40), limit(2, 12)
			return mk(fmt.Sprintf("Uma época SVRG executa %d passos internos e uma passagem completa custando %d avaliações de gradiente. Informe as avaliações por época.", inner, full), inner+full,
				fmt.Sprintf("A época custa %d + %d = %d avaliações.", inner, full, inner+full))
		},
		func() trio {
			variance, steps := limit(6, 80), limit(1, 9)
			return mk(fmt.Sprintf("Após %d passos internos uma variância SVRG de %d é dividida por %d. Informe a variância reduzida usando divisão inteira.", steps, variance, steps+1), variance/(steps+1),
				fmt.Sprintf("%d dividido por %d é %d.", variance, steps+1, variance/(steps+1)))
		},
	},
	"optim.saga": {
		func() trio {
			table, epochs := limit(4, 16), limit(2, 6)
			return mk(fmt.Sprintf("SAGA mantém %d gradientes armazenados e realiza %d épocas. Informe o total de leituras da tabela.", table, epochs), table*epochs,
				fmt.Sprintf("%d leituras por época ao longo de %d épocas é %d.", table, epochs, table*epochs))
		},
		func() trio {
			stored, delta := limit(1, 30), limit(-6, 6)
			return mk(fmt.Sprintf("Uma tabela SAGA armazena o gradiente %d e o substitui por %d adicionado. Informe o valor armazenado depois.", stored, delta), stored+delta,
				fmt.Sprintf("%d + (%d) = %d.", stored, delta, stored+delta))
		},
		func() trio {
			stored, reads := limit(3, 12), limit(2, 7)
			return mk(fmt.Sprintf("Cada um dos %d gradientes armazenados é lido %d vezes por varredura. Informe as leituras por varredura.", stored, reads), stored*reads,
				fmt.Sprintf("%d vezes %d é %d.", stored, reads, stored*reads))
		},
	},
	"optim.sag": {
		func() trio {
			base, count, extra := limit(1, 12), limit(2, 9), limit(0, 5)
			sum := base*count + extra
			return mk(fmt.Sprintf("SAG faz a média de %d gradientes armazenados cuja soma é %d. Informe a média usando divisão inteira.", count, sum), sum/count,
				fmt.Sprintf("%d dividido por %d é %d, que é a média usada pelo passo.", sum, count, sum/count))
		},
		func() trio {
			total, updated := limit(6, 24), limit(1, 5)
			return mk(fmt.Sprintf("Uma tabela SAG tem %d entradas e uma execução curta atualiza %d delas. Informe o número nunca tocado.", total, updated), total-updated,
				fmt.Sprintf("%d - %d = %d entradas permanecem em seu valor inicial.", total, updated, total-updated))
		},
		func() trio {
			sum, old, delta := limit(20, 80), limit(1, 9), limit(-4, 4)
			return mk(fmt.Sprintf("Uma soma armazenada SAG é %d e a entrada %d é substituída por %d. Informe a nova soma.", sum, old, old+delta), sum+delta,
				fmt.Sprintf("A soma muda em (%d) - %d = %d, então ela se torna %d.", old+delta, old, delta, sum+delta))
		},
	},
	"optim.control_variate": {
		func() trio {
			g, c, h, mean := limit(2, 20), limit(1, 5), limit(2, 20), limit(1, 10)
			return mk(fmt.Sprintf("Um estimador de variável de controle é g - c(h - m) com g = %d, c = %d, h = %d e m = %d. Informe seu valor.", g, c, h, mean), g-c*(h-mean),
				fmt.Sprintf("%d - %d·(%d - %d) = %d.", g, c, h, mean, g-c*(h-mean)))
		},
		func() trio {
			base, corr := limit(1, 9), limit(1, 9)
			return mk(fmt.Sprintf("Um estimador correlacionado mantém (1 - ρ²) de uma variância de %d, com ρ = 0,%d. Informe a variância restante em centésimos.", base*100, corr), base*(100-corr*corr),
				fmt.Sprintf("(1 - 0,%d²)·%d = %d centésimos.", corr, base*100, base*(100-corr*corr)))
		},
		func() trio {
			ratio, variance := limit(1, 9), limit(1, 9)
			return mk(fmt.Sprintf("O coeficiente de controle ótimo é c / v. Com c = %d e v = %d ele é um número inteiro. Informe-o.", ratio*variance, variance), ratio,
				fmt.Sprintf("%d dividido por %d é %d.", ratio*variance, variance, ratio))
		},
	},
	"optim.importance_sampling": {
		func() trio {
			weight, total := limit(1, 9), limit(10, 60)
			return mk(fmt.Sprintf("Pesos de importância de %d são normalizados por um total de %d. Informe o numerador de um peso normalizado sobre esse denominador.", weight, total), weight,
				fmt.Sprintf("O peso normalizado é %d/%d, então o numerador é %d.", weight, total, weight))
		},
		func() trio {
			ratio, base := limit(1, 9), limit(1, 9)
			return mk(fmt.Sprintf("Uma razão de verossimilhança é p/q com p = %d e q = %d. Informe p/q quando for um número inteiro.", ratio*base, base), ratio,
				fmt.Sprintf("%d dividido por %d é %d.", ratio*base, base, ratio))
		},
		func() trio {
			weight, count := limit(2, 15), limit(2, 9)
			return mk(fmt.Sprintf("Um peso de importância de %d é somado ao longo de %d amostras. Informe o total.", weight, count), weight*count,
				fmt.Sprintf("%d vezes %d é %d.", weight, count, weight*count))
		},
	},
	"optim.stratified_sampling": {
		func() trio {
			strata, each := limit(2, 12), limit(2, 14)
			return mk(fmt.Sprintf("Uma amostra estratificada retira %d itens de cada um de %d estratos. Informe o tamanho da amostra.", each, strata), strata*each,
				fmt.Sprintf("%d estratos vezes %d itens é %d.", strata, each, strata*each))
		},
		func() trio {
			strata, within, between := limit(2, 5), limit(1, 9), limit(1, 20)
			return mk(fmt.Sprintf("Uma variância estratificada é v/k + b com variância interna %d, %d estratos e variância entre estratos %d. Informe-a.", within*strata, strata, between), within+between,
				fmt.Sprintf("%d/%d + %d = %d.", within*strata, strata, between, within+between))
		},
		func() trio {
			per, strata, extra := limit(2, 12), limit(2, 8), limit(0, 5)
			return mk(fmt.Sprintf("%d amostras são divididas em %d estratos com %d sobrando. Informe o tamanho do menor estrato.", per*strata+extra, strata, extra), per,
				fmt.Sprintf("%d dividido por %d é %d com resto %d, então o menor estrato contém %d.", per*strata+extra, strata, per*strata+extra-per*strata, extra, per))
		},
	},
	"optim.rank_one_sampling": {
		func() trio {
			u, v := limit(2, 15), limit(2, 9)
			return mk(fmt.Sprintf("Uma atualização de posto um é u vᵀ com u = %d e v = %d em uma dimensão. Informe sua única entrada.", u, v), u*v,
				fmt.Sprintf("%d vezes %d é %d.", u, v, u*v))
		},
		func() trio {
			kept, of := limit(1, 9), 10*limit(1, 10)
			return mk(fmt.Sprintf("Um esboço de posto um mantém %d de %d coordenadas. Informe a porcentagem mantida.", kept, of), kept*100/of,
				fmt.Sprintf("%d·100/%d = %d por cento.", kept, of, kept*100/of))
		},
		func() trio {
			rows, cols := limit(2, 20), limit(2, 20)
			return mk(fmt.Sprintf("Um fator de posto um armazena um vetor de comprimento %d e um vetor de comprimento %d. Informe as entradas armazenadas.", rows, cols), rows+cols,
				fmt.Sprintf("%d + %d = %d entradas.", rows, cols, rows+cols))
		},
	},
	"optim.svrg_epoch": {
		func() trio {
			inner := limit(5, 40)
			return mk(fmt.Sprintf("Uma época do SVRG executa %d passos internos e um snapshot. Informe suas avaliações de gradiente.", inner), inner+1,
				fmt.Sprintf("%d passos internos mais o snapshot dão %d avaliações.", inner, inner+1))
		},
		func() trio {
			epochs, cost := limit(2, 20), limit(2, 12)
			return mk(fmt.Sprintf("Uma execução leva %d épocas a %d avaliações cada. Informe o total.", epochs, cost), epochs*cost,
				fmt.Sprintf("%d vezes %d é %d.", epochs, cost, epochs*cost))
		},
		func() trio {
			epochs, period := limit(6, 40), limit(2, 5)
			return mk(fmt.Sprintf("Um snapshot é atualizado a cada %d épocas. Ao longo de %d épocas, informe o número de atualizações.", period, epochs), epochs/period,
				fmt.Sprintf("%d dividido por %d é %d atualizações.", epochs, period, epochs/period))
		},
	},
	"optim.gradient_aggregation": {
		func() trio {
			workers, each := limit(2, 12), limit(2, 10)
			return mk(fmt.Sprintf("%d trabalhadores enviam %d gradientes cada. Informe a contagem agregada.", workers, each), workers*each,
				fmt.Sprintf("%d vezes %d é %d.", workers, each, workers*each))
		},
		func() trio {
			nodes := limit(2, 40)
			return mk(fmt.Sprintf("Um all-reduce em anel sobre %d nós envia uma mensagem por par ordenado. Informe as mensagens.", nodes), nodes*(nodes-1),
				fmt.Sprintf("%d·(%d - 1) = %d mensagens.", nodes, nodes, nodes*(nodes-1)))
		},
		func() trio {
			a, b, w := limit(2, 20), limit(2, 20), limit(2, 6)
			return mk(fmt.Sprintf("Duas somas parciais %d e %d são combinadas com pesos 1 e %d. Informe o agregado.", a, b, w), a+w*b,
				fmt.Sprintf("%d + %d·%d = %d.", a, w, b, a+w*b))
		},
	},
	"optim.variance_bound": {
		func() trio {
			sigma := limit(2, 40)
			return mk(fmt.Sprintf("Um gradiente tem desvio padrão %d. Informe sua variância.", sigma), sigma*sigma,
				fmt.Sprintf("%d ao quadrado é %d.", sigma, sigma*sigma))
		},
		func() trio {
			batch, reduced := limit(2, 5), limit(1, 9)
			return mk(fmt.Sprintf("Um lote de %d faz a média de gradientes cujo desvio padrão é %d. Informe o desvio reduzido ao quadrado.", batch, batch*reduced), reduced*reduced,
				fmt.Sprintf("O desvio médio é %d, cujo quadrado é %d.", reduced, reduced*reduced))
		},
		func() trio {
			batch, bound := limit(2, 9), limit(1, 9)
			return mk(fmt.Sprintf("Um limite de variância é C/n com C = %d e n = %d. Informe o limite.", bound*batch, batch), bound,
				fmt.Sprintf("%d dividido por %d é %d.", bound*batch, batch, bound))
		},
	},

	// -----------------------------------------------------------------------
	// Adaptive methods
	// -----------------------------------------------------------------------
	"optim.adadelta": {
		func() trio {
			g := 2 * limit(1, 25)
			return mk(fmt.Sprintf("Adadelta com decaimento de um meio adiciona metade do gradiente ao quadrado %d². Informe a quantidade adicionada.", g), g*g/2,
				fmt.Sprintf("Metade de %d é %d.", g*g, g*g/2))
		},
		func() trio {
			value := limit(1, 30)
			return mk(fmt.Sprintf("Uma raiz quadrada média calcula a média de dois valores ao quadrado iguais %d² e %d². Informe a raiz quadrada média.", value, value), value,
				fmt.Sprintf("A média de %d é %d, cuja raiz quadrada é %d.", value*value, value*value, value))
		},
		func() trio {
			first, second := 2*limit(1, 10), 2*limit(1, 10)
			return mk(fmt.Sprintf("Dois quadrados acumulados %d e %d são calculados em média. Informe a média.", first, second), (first+second)/2,
				fmt.Sprintf("(%d + %d)/2 = %d.", first, second, (first+second)/2))
		},
	},
	"optim.rmsprop": {
		func() trio {
			old, grad := 2*limit(1, 10), 2*limit(1, 8)
			return mk(fmt.Sprintf("RMSProp com decaimento de um meio atualiza a média dos quadrados %d usando o novo quadrado %d². Informe a nova média.", old, grad), old/2+grad*grad/2,
				fmt.Sprintf("%d/2 + %d/2 = %d.", old, grad*grad, old/2+grad*grad/2))
		},
		func() trio {
			root, rate := limit(1, 20), limit(1, 9)
			return mk(fmt.Sprintf("Um passo divide uma taxa de %d pela raiz quadrada média %d. Informe o passo.", rate*root, root), rate,
				fmt.Sprintf("%d dividido por %d é %d.", rate*root, root, rate))
		},
		func() trio {
			a, b := limit(2, 20), limit(2, 20)
			return mk(fmt.Sprintf("Duas médias móveis %d e %d são combinadas como (a + 3b)/4. Informe o numerador a + 3b.", a, b), a+3*b,
				fmt.Sprintf("%d + 3·%d = %d.", a, b, a+3*b))
		},
	},
	"optim.adamw": {
		func() trio {
			decay, scale := limit(1, 9), limit(1, 10)
			return mk(fmt.Sprintf("AdamW subtrai um decaimento de um décimo vezes %d de um peso de %d dezenas. Informe a quantidade subtraída.", decay, scale), decay*scale,
				fmt.Sprintf("%d décimos de %d dezenas é %d.", decay, scale, decay*scale))
		},
		func() trio {
			decay, weight := limit(1, 9), limit(2, 20)
			return mk(fmt.Sprintf("Uma penalidade desacoplada multiplica o decaimento %d pelo peso %d. Informe o produto.", decay, weight), decay*weight,
				fmt.Sprintf("%d vezes %d é %d.", decay, weight, decay*weight))
		},
		func() trio {
			first, second := limit(1, 9), limit(1, 9)
			return mk(fmt.Sprintf("Duas forças de regularização %d e %d são combinadas. Informe a soma delas.", first, second), first+second,
				fmt.Sprintf("%d + %d = %d.", first, second, first+second))
		},
	},
	"optim.amsgrad": {
		func() trio {
			a, b := limit(2, 30), limit(2, 30)
			return mk(fmt.Sprintf("AMSGrad mantém o máximo das médias dos quadrados %d e %d. Informe o máximo.", a, b), maxInt(a, b),
				fmt.Sprintf("O maior entre %d e %d é %d.", a, b, maxInt(a, b)))
		},
		func() trio {
			a, b, c := limit(2, 20), limit(2, 20), limit(2, 20)
			return mk(fmt.Sprintf("Três médias dos quadrados %d, %d e %d são reduzidas ao seu máximo. Informe-o.", a, b, c), maxInt(a, maxInt(b, c)),
				fmt.Sprintf("O maior dos três é %d.", maxInt(a, maxInt(b, c))))
		},
		func() trio {
			root, scale := limit(1, 15), limit(1, 9)
			return mk(fmt.Sprintf("Um passo divide um gradiente de %d dezenas pela raiz quadrada %d. Informe o passo.", scale*root, root), scale,
				fmt.Sprintf("%d dividido por %d é %d.", scale*root, root, scale))
		},
	},
	"optim.bias_correction": {
		func() trio {
			moment := limit(1, 30)
			return mk(fmt.Sprintf("O primeiro momento %d é corrigido por 1/(1 - 0,9), que é um fator de dez. Informe o momento corrigido.", moment), 10*moment,
				fmt.Sprintf("10·%d = %d.", moment, 10*moment))
		},
		func() trio {
			moment := limit(1, 30)
			return mk(fmt.Sprintf("O segundo momento %d é corrigido por 1/(1 - 0,99), que é um fator de cem. Informe o momento corrigido.", moment), 100*moment,
				fmt.Sprintf("100·%d = %d.", moment, 100*moment))
		},
		func() trio {
			steps := limit(1, 25)
			return mk(fmt.Sprintf("Uma correção de viés divide por 1 - (1/2)^t e 2^t é %d. Informe t.", 1<<steps), steps,
				fmt.Sprintf("2^%d = %d.", steps, 1<<steps))
		},
	},
	"optim.learning_rate_decay": {
		func() trio {
			rate, step := limit(1, 10), limit(1, 9)
			return mk(fmt.Sprintf("Uma taxa é η/(1 + k t) com η = %d e k t = %d, escolhidos de modo que o resultado seja inteiro. Informe a taxa decaída.", rate*(1+step), step), rate,
				fmt.Sprintf("%d dividido por %d é %d.", rate*(1+step), 1+step, rate))
		},
		func() trio {
			base, halvings := limit(1, 9), limit(1, 6)
			return mk(fmt.Sprintf("Uma taxa de %d é reduzida à metade %d vezes. Informe o resultado.", base<<halvings, halvings), base,
				fmt.Sprintf("%d dividido por %d é %d.", base<<halvings, 1<<halvings, base))
		},
		func() trio {
			base := limit(1, 20)
			return mk(fmt.Sprintf("Um decaimento linear a partir de %d atinge três quartos do seu valor no tempo dado. Informe esse valor.", 4*base), 3*base,
				fmt.Sprintf("Três quartos de %d é %d.", 4*base, 3*base))
		},
	},
	"optim.warmup": {
		func() trio {
			rate := 2 * limit(1, 20)
			return mk(fmt.Sprintf("Um aquecimento atinge a taxa %d no seu final. No passo intermediário ela é metade. Informe essa taxa.", rate), rate/2,
				fmt.Sprintf("Metade de %d é %d.", rate, rate/2))
		},
		func() trio {
			warm, decay := limit(2, 20), limit(2, 30)
			return mk(fmt.Sprintf("Um cronograma aquece por %d passos e decai por %d. Informe seu comprimento total.", warm, decay), warm+decay,
				fmt.Sprintf("%d + %d = %d.", warm, decay, warm+decay))
		},
		func() trio {
			base, step := limit(1, 10), limit(1, 6)
			return mk(fmt.Sprintf("Um aquecimento escala uma taxa base de %d pelo passo %d de um período de %d. Informe a taxa escalada quando o período é quatro vezes o passo.", base*4, step, 4*step), base,
				fmt.Sprintf("A escala é %d/%d = 1/4, então %d se torna %d.", step, 4*step, base*4, base))
		},
	},
	"optim.adaptive_regret": {
		func() trio {
			root := limit(1, 20)
			return mk(fmt.Sprintf("Um limite de arrependimento adaptativo é a raiz quadrada de T. Com T = %d, informe o limite.", root*root), root,
				fmt.Sprintf("A raiz quadrada de %d é %d.", root*root, root))
		},
		func() trio {
			exponent := limit(1, 25)
			return mk(fmt.Sprintf("Um limite de arrependimento é log T com T = 2^t. Em t = %d, informe o limite.", exponent), exponent,
				fmt.Sprintf("log de 2^%d é %d.", exponent, exponent))
		},
		func() trio {
			constant, root := limit(2, 12), limit(2, 12)
			return mk(fmt.Sprintf("Um limite é C·sqrt(T) com C = %d e sqrt(T) = %d. Informe o limite.", constant, root), constant*root,
				fmt.Sprintf("%d vezes %d é %d.", constant, root, constant*root))
		},
	},
	"optim.per_coordinate_rate": {
		func() trio {
			first, second := limit(1, 20), limit(1, 20)
			return mk(fmt.Sprintf("Duas coordenadas usam taxas %d e %d. Informe a soma delas.", first, second), first+second,
				fmt.Sprintf("%d + %d = %d.", first, second, first+second))
		},
		func() trio {
			entries, coords := limit(2, 9), limit(2, 20)
			return mk(fmt.Sprintf("Um pré-condicionador diagonal armazena %d entradas para cada uma de %d coordenadas. Insira as entradas armazenadas.", entries, coords), entries*coords,
				fmt.Sprintf("%d vezes %d é %d.", entries, coords, entries*coords))
		},
		func() trio {
			root, scale := limit(1, 15), limit(1, 9)
			return mk(fmt.Sprintf("Uma taxa de coordenada é η/sqrt(G) com η = %d e sqrt(G) = %d. Insira a taxa.", scale*root, root), scale,
				fmt.Sprintf("%d dividido por %d é %d.", scale*root, root, scale))
		},
	},
	"optim.weight_decay": {
		func() trio {
			decay, tenths := limit(1, 9), limit(1, 10)
			return mk(fmt.Sprintf("Uma penalidade L2 de %d décimos vezes um peso de %d dezenas soma-se ao gradiente. Insira o valor adicionado.", decay, tenths), decay*tenths,
				fmt.Sprintf("%d décimos de %d dezenas é %d.", decay, tenths, decay*tenths))
		},
		func() trio {
			total, each := limit(2, 12), limit(1, 9)
			return mk(fmt.Sprintf("Uma penalidade soma %d pesos de %d cada. Insira o total.", total, each), total*each,
				fmt.Sprintf("%d vezes %d é %d.", total, each, total*each))
		},
		func() trio {
			// The answer space is half the weight range. Thirty values rather
			// than twenty keeps 200 draws above the twenty-distinct design
			// target with certainty instead of leaving it to sampling luck.
			weight := 2 * limit(1, 30)
			return mk(fmt.Sprintf("O decaimento desacoplado multiplica um peso de %d por um meio. Insira o resultado.", weight), weight/2,
				fmt.Sprintf("Metade de %d é %d.", weight, weight/2))
		},
	},
}

func registerWave13(reg *generator.Registry) {
	for id, families := range wave13Families {
		reg.Register(id, &w12Gen{families: families})
	}
	for id, families := range wave13FamiliesB {
		reg.Register(id, &w12Gen{families: families})
	}
	for id, families := range wave13FamiliesC {
		reg.Register(id, &w12Gen{families: families})
	}
}
